const app = getApp()

function request(path, options = {}) {
  const { method = 'GET', data } = options
  return new Promise((resolve, reject) => {
    wx.request({
      url: `${app.globalData.apiBase}${path}`,
      method,
      data,
      header: {
        'Content-Type': 'application/json',
        'x-wx-openid': 'dev-openid-default',
      },
      success(res) {
        if (res.statusCode === 200) resolve(res.data)
        else reject(res.data)
      },
      fail(err) { reject(err) }
    })
  })
}

/**
 * 对话请求 — 后端返回完整 SSE 文本，前端模拟流式逐字显示
 */
function sendMessage(data, onDelta, onDone, onError) {
  let conversationId = 0

  wx.request({
    url: `${app.globalData.apiBase}/api/v1/chat/send`,
    method: 'POST',
    data,
    responseType: 'text',
    header: {
      'Content-Type': 'application/json',
      'x-wx-openid': 'dev-openid-default',
    },
    success(res) {
      const body = res.data || ''
      const lines = body.split('\n')
      const chunks = []

      for (const line of lines) {
        const trimmed = line.trim()
        if (!trimmed.startsWith('data: ')) continue
        try {
          const p = JSON.parse(trimmed.slice(6))
          if (p.type === 'start') { conversationId = p.conversation_id }
          else if (p.type === 'delta') { chunks.push(p.content) }
        } catch (_) {}
      }

      // 模拟流式：每个 chunk 间隔 20ms 发出，形成打字机效果
      let i = 0
      const tick = () => {
        if (i < chunks.length) {
          onDelta(chunks[i])
          i++
          setTimeout(tick, 20)
        } else {
          onDone(conversationId)
        }
      }
      if (chunks.length > 0) tick()
      else onDone(conversationId)
    },
    fail(err) {
      if (onError) onError(err)
    }
  })
}

module.exports = {
  request,
  sendMessage,
  getHistory(convId) {
    return request(`/api/v1/chat/history?conversation_id=${convId}`)
  },
  getConversations() {
    return request('/api/v1/conversations')
  },
  deleteConversation(convId) {
    return request('/api/v1/conversation', { method: 'DELETE', data: { conversation_id: convId } })
  }
}
