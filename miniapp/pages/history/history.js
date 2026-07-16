const api = require('../../utils/api')

Page({
  data: {
    list: []
  },

  onShow() {
    this.loadList()
  },

  async loadList() {
    try {
      const res = await api.getConversations()
      this.setData({ list: res.data.list || [] })
    } catch (e) {
      console.error('加载历史列表失败:', e)
      wx.showToast({ title: '加载失败', icon: 'none' })
    }
  },

  // 打开对话
  openChat(e) {
    const id = e.currentTarget.dataset.id
    // 返回对话页并传递选中的对话 ID
    const pages = getCurrentPages()
    const prevPage = pages[pages.length - 2]
    if (prevPage && prevPage.loadConversation) {
      prevPage.loadConversation(id)
      wx.navigateBack()
    }
  },

  // 返回
  goBack() {
    wx.navigateBack()
  }
})
