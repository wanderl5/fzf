# frozen_string_literal: true

require_relative 'lib/common'

# Test cases for API server
class TestServer < TestInteractive
  def test_listen
    { '--listen 6266' => -> { URI('http://localhost:6266') },
      "--listen --sync --bind 'start:execute-silent:echo $FZF_PORT > /tmp/fzf-port'" =>
        -> { URI("http://localhost:#{File.read('/tmp/fzf-port').chomp}") } }.each do |opts, fn|
      tmux.send_keys "seq 10 | fzf #{opts}", :Enter
      tmux.until { |lines| assert_equal 10, lines.match_count }
      state = JSON.parse(Net::HTTP.get(fn.call), symbolize_names: true)
      assert_equal 10, state[:totalCount]
      assert_equal 10, state[:matchCount]
      assert_empty state[:query]
      assert_equal({ index: 0, text: '1' }, state[:current])

      # No positions when query is empty
      state[:matches].each do |m|
        assert_nil m[:positions]
      end
      assert_nil state[:current][:positions] if state[:current]

      # Positions with a single-character query
      Net::HTTP.post(fn.call, 'change-query(1)')
      tmux.until { |lines| assert_equal 2, lines.match_count }
      state = JSON.parse(Net::HTTP.get(fn.call), symbolize_names: true)
      assert_equal [0], state[:current][:positions]
      state[:matches].each do |m|
        assert_includes m[:text], '1'
        assert_equal [m[:text].index('1')], m[:positions]
      end

      # Positions with a multi-character query; verify sorted ascending
      Net::HTTP.post(fn.call, 'change-query(10)')
      tmux.until { |lines| assert_equal 1, lines.match_count }
      state = JSON.parse(Net::HTTP.get(fn.call), symbolize_names: true)
      assert_equal '10', state[:current][:text]
      assert_equal [0, 1], state[:current][:positions]
      assert_equal state[:current][:positions], state[:current][:positions].sort

      # No match - no current item
      Net::HTTP.post(fn.call, 'change-query(yo)+reload(seq 100)+change-prompt:hundred> ')
      tmux.until { |lines| assert_equal 100, lines.item_count }
      tmux.until { |lines| assert_equal 'hundred> yo', lines[-1] }
      state = JSON.parse(Net::HTTP.get(fn.call), symbolize_names: true)
      assert_equal 100, state[:totalCount]
      assert_equal 0, state[:matchCount]
      assert_equal 'yo', state[:query]
      assert_nil state[:current]

      teardown
      setup
    end
  end

  def test_listen_with_api_key
    uri = URI('http://localhost:6266')
    tmux.send_keys 'seq 10 | FZF_API_KEY=123abc fzf --listen 6266', :Enter
    tmux.until { |lines| assert_equal 10, lines.match_count }
    # Incorrect API Key
    [nil, { 'x-api-key' => '' }, { 'x-api-key' => '124abc' }].each do |headers|
      res = Net::HTTP.post(uri, 'change-query(yo)+reload(seq 100)+change-prompt:hundred> ', headers)
      assert_equal '401', res.code
      assert_equal 'Unauthorized', res.message
      assert_equal "invalid api key\n", res.body

      res = Net::HTTP.get_response(uri, headers)
      assert_equal '401', res.code
      assert_equal 'Unauthorized', res.message
      assert_equal "invalid api key\n", res.body
    end

    # Valid API Key
    [{ 'x-api-key' => '123abc' }, { 'X-API-Key' => '123abc' }].each do |headers|
      res = Net::HTTP.post(uri, 'change-query(yo)+reload(seq 100)+change-prompt:hundred> ', headers)
      assert_equal '200', res.code
      tmux.until { |lines| assert_equal 100, lines.item_count }
      tmux.until { |lines| assert_equal 'hundred> yo', lines[-1] }

      res = Net::HTTP.get_response(uri, headers)
      assert_equal '200', res.code
      assert_equal 'yo', JSON.parse(res.body, symbolize_names: true)[:query]
    end
  end

  def test_listen_pagination_params
    uri = URI('http://localhost:6266')
    tmux.send_keys 'seq 100 | fzf --listen 6266', :Enter
    tmux.until { |lines| assert_equal 100, lines.match_count }

    # Test 1: Default limit=100
    state = JSON.parse(Net::HTTP.get(uri), symbolize_names: true)
    assert_equal 100, state[:matchCount]
    assert_equal 100, state[:matches].length

    # Test 2: Custom limit=10
    uri_limit10 = URI('http://localhost:6266?limit=10')
    state = JSON.parse(Net::HTTP.get(uri_limit10), symbolize_names: true)
    assert_equal 100, state[:matchCount]
    assert_equal 10, state[:matches].length

    # Test 3: Offset pagination
    uri_offset5 = URI('http://localhost:6266?limit=10&offset=5')
    state = JSON.parse(Net::HTTP.get(uri_offset5), symbolize_names: true)
    assert_equal 100, state[:matchCount]
    assert_equal 10, state[:matches].length
    assert_equal '6', state[:matches][0][:text]

    # Test 4: Negative offset should return 400 with JSON error
    uri_neg_offset = URI('http://localhost:6266?offset=-1')
    res = Net::HTTP.get_response(uri_neg_offset)
    assert_equal '400', res.code
    assert_equal 'Bad Request', res.message
    error_body = JSON.parse(res.body, symbolize_names: true)
    assert_includes error_body[:error], 'offset'

    # Test 5: Offset >= matchCount should return 400
    uri_out_of_range = URI('http://localhost:6266?offset=100')
    res = Net::HTTP.get_response(uri_out_of_range)
    assert_equal '400', res.code
    error_body = JSON.parse(res.body, symbolize_names: true)
    assert_includes error_body[:error], 'offset'

    # Test 6: Large limit should be truncated to maxLimit(1000) with X-Truncated header
    uri_large_limit = URI('http://localhost:6266?limit=999999')
    res = Net::HTTP.get_response(uri_large_limit)
    assert_equal '200', res.code
    assert_equal 'true', res['X-Truncated']
    state = JSON.parse(res.body, symbolize_names: true)
    assert_equal 100, state[:matchCount]
    assert_equal 100, state[:matches].length

    # Test 7: Verify offset=99 is valid (last item)
    uri_last_item = URI('http://localhost:6266?limit=1&offset=99')
    state = JSON.parse(Net::HTTP.get(uri_last_item), symbolize_names: true)
    assert_equal 100, state[:matchCount]
    assert_equal 1, state[:matches].length
    assert_equal '100', state[:matches][0][:text]

    # Test 8: Negative limit should use default limit
    uri_neg_limit = URI('http://localhost:6266?limit=-10')
    state = JSON.parse(Net::HTTP.get(uri_neg_limit), symbolize_names: true)
    assert_equal 100, state[:matchCount]
    assert_equal 100, state[:matches].length
  end

  def test_listen_pagination_with_many_items
    uri = URI('http://localhost:6266')
    tmux.send_keys 'seq 2000 | fzf --listen 6266', :Enter
    tmux.until { |lines| assert_equal 2000, lines.match_count }

    # Test: Large limit should be truncated to 1000 with X-Truncated header
    uri_large = URI('http://localhost:6266?limit=999999')
    res = Net::HTTP.get_response(uri_large)
    assert_equal '200', res.code
    assert_equal 'true', res['X-Truncated']
    state = JSON.parse(res.body, symbolize_names: true)
    assert_equal 2000, state[:matchCount]
    assert_equal 1000, state[:matches].length

    # Test: limit=1001 should also be truncated
    uri_1001 = URI('http://localhost:6266?limit=1001')
    res = Net::HTTP.get_response(uri_1001)
    assert_equal '200', res.code
    assert_equal 'true', res['X-Truncated']
    state = JSON.parse(res.body, symbolize_names: true)
    assert_equal 2000, state[:matchCount]
    assert_equal 1000, state[:matches].length

    # Test: limit=1000 should NOT be truncated
    uri_1000 = URI('http://localhost:6266?limit=1000')
    res = Net::HTTP.get_response(uri_1000)
    assert_equal '200', res.code
    assert_nil res['X-Truncated']
    state = JSON.parse(res.body, symbolize_names: true)
    assert_equal 2000, state[:matchCount]
    assert_equal 1000, state[:matches].length

    # Test: Pagination through multiple pages
    page1 = JSON.parse(Net::HTTP.get(URI('http://localhost:6266?limit=1000&offset=0')), symbolize_names: true)
    page2 = JSON.parse(Net::HTTP.get(URI('http://localhost:6266?limit=1000&offset=1000')), symbolize_names: true)
    
    assert_equal 2000, page1[:matchCount]
    assert_equal 2000, page2[:matchCount]
    assert_equal 1000, page1[:matches].length
    assert_equal 1000, page2[:matches].length
    assert_equal '1', page1[:matches][0][:text]
    assert_equal '1001', page2[:matches][0][:text]
  end

  def test_listen_pagination_zero_matchcount
    uri = URI('http://localhost:6266')
    tmux.send_keys 'seq 100 | fzf --listen 6266', :Enter
    tmux.until { |lines| assert_equal 100, lines.match_count }

    # Change to a query that has no matches
    Net::HTTP.post(uri, 'change-query(nonexistentxyz)')
    tmux.until { |lines| assert_equal 0, lines.match_count }

    # Test: When matchCount=0, any offset should NOT return 400 (it's a valid "no results" state)
    uri_offset = URI('http://localhost:6266?offset=100')
    res = Net::HTTP.get_response(uri_offset)
    assert_equal '200', res.code
    state = JSON.parse(res.body, symbolize_names: true)
    assert_equal 0, state[:matchCount]
    assert_equal 0, state[:matches].length

    # But negative offset should still return 400
    uri_neg_offset = URI('http://localhost:6266?offset=-1')
    res = Net::HTTP.get_response(uri_neg_offset)
    assert_equal '400', res.code
  end
end
