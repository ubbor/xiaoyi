const api = require('../../utils/api')

// 欢迎页引导（含图标）
const SUGGESTIONS = [
  { text: '帮我写一份工作周报', icon: '📝' },
  { text: '解释什么是机器学习', icon: '🧠' },
  { text: '推荐几本好看的科幻小说', icon: '🚀' },
  { text: '用中文翻译这段话：Hello', icon: '🌐' }
]

Page({
  data: {
    messages: [],
    inputText: '',
    sending: false,
    scrollToView: '',
    showDate: false,
    dateText: '',
    conversationId: 0,
    suggestions: SUGGESTIONS.map(s => s.text),
    suggestIcons: SUGGESTIONS.map(s => s.icon),
    loading: true
  },

  onLoad() {
    this.formatToday()
    this.loadLatestConversation()
  },

  // 自动加载最近一次对话
  async loadLatestConversation() {
    try {
      const res = await api.getConversations()
      const list = (res && res.data && res.data.list) || []
      if (list.length > 0) {
        await this.loadConversation(list[0].id)
      }
    } catch (e) {
      console.error('加载历史对话失败:', e)
    }
    this.setData({ loading: false })
  },

  // 加载指定对话历史
  async loadConversation(convId) {
    try {
      const res = await api.getHistory(convId)
      const list = (res && res.data && res.data.list) || []
      const messages = list.map((m, i) => ({
        id: `hist-${i}`,
        role: m.role,
        content: m.content,
        streaming: false
      }))
      this.setData({
        messages,
        conversationId: convId,
        scrollToView: 'msg-bottom'
      })
    } catch (e) {
      console.error('加载对话失败:', e)
    }
  },

  onInput(e) {
    this.setData({ inputText: e.detail.value })
  },

  tapSuggestion(e) {
    const text = e.currentTarget.dataset.text
    this.setData({ inputText: text })
    this.sendMessage()
  },

  sendMessage() {
    const text = this.data.inputText.trim()
    if (!text || this.data.sending) return

    const userMsg = {
      id: `u-${Date.now()}`,
      role: 'user',
      content: text,
      streaming: false
    }
    const aiMsg = {
      id: `a-${Date.now()}`,
      role: 'assistant',
      content: '',
      streaming: true
    }
    const messages = [...this.data.messages, userMsg, aiMsg]

    this.setData({
      messages,
      inputText: '',
      sending: true,
      scrollToView: 'msg-bottom'
    })

    const aiIndex = messages.length - 1
    const that = this

    api.sendMessage(
      { conversation_id: this.data.conversationId, message: text },
      (content) => {
        const msgs = that.data.messages
        if (msgs[aiIndex]) {
          msgs[aiIndex].content += content
          that.setData({
            messages: msgs,
            scrollToView: 'msg-bottom'
          })
        }
      },
      (convId) => {
        const msgs = that.data.messages
        if (msgs[aiIndex]) {
          msgs[aiIndex].streaming = false
        }
        that.setData({
          messages: msgs,
          sending: false,
          conversationId: convId || that.data.conversationId,
          scrollToView: 'msg-bottom'
        })
      },
      (err) => {
        const msgs = that.data.messages
        if (msgs[aiIndex]) {
          msgs[aiIndex].streaming = false
          msgs[aiIndex].error = true
        }
        that.setData({
          messages: msgs,
          sending: false
        })
        console.error('Send error:', err)
      }
    )
  },

  retryMessage(e) {
    const msgId = e.currentTarget.dataset.id
    const msgs = this.data.messages
    const idx = msgs.findIndex(m => m.id === msgId)
    if (idx > 0 && msgs[idx - 1].role === 'user') {
      const userMsg = msgs[idx - 1]
      msgs.splice(idx, 1)
      this.setData({
        messages: msgs,
        inputText: userMsg.content
      })
      this.sendMessage()
    }
  },

  formatToday() {
    const now = new Date()
    const y = now.getFullYear()
    const m = now.getMonth() + 1
    const d = now.getDate()
    const week = ['日', '一', '二', '三', '四', '五', '六']
    this.setData({
      showDate: true,
      dateText: `${y}年${m}月${d}日 星期${week[now.getDay()]}`
    })
  }
})
