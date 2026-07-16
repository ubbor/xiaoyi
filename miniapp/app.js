App({
  onLaunch() {
    // 云托管初始化（上线时取消注释）
    // if (wx.cloud) {
    //   wx.cloud.init({ env: 'your-env-id' })
    // }
    console.log('小易 AI 启动')
  },

  globalData: {
    // 云托管环境 ID（上线时填写）
    cloudEnv: 'your-env-id',
    // API 基础路径（本地开发用，上线后使用 callContainer）
    apiBase: 'http://localhost:8080',
  }
})
