import { defineConfig } from 'vitepress'

// GitHub Pages 部署在 https://xuejike.github.io/mygo-dsl/ 子路径下
export default defineConfig({
  lang: 'zh-CN',
  title: 'mygo-dsl',
  description: '面向 mygo 桌面 UI 框架的 Vue 风格声明式界面 DSL',
  base: '/mygo-dsl/',
  lastUpdated: true,
  cleanUrls: true,

  themeConfig: {
    nav: [
      { text: '指南', link: '/guide/introduction', activeMatch: '/guide/' },
      { text: '参考', link: '/reference/api', activeMatch: '/reference/' },
      { text: 'Agent Skill', link: '/skill' },
      { text: 'mygo', link: 'https://github.com/egoist/mygo' },
      { text: 'onevra 扩展库', link: 'https://xuejike.github.io/mygo-dsl-onevra/' },
      { text: 'GitHub', link: 'https://github.com/xuejike/mygo-dsl' }
    ],

    sidebar: {
      '/guide/': [
        {
          text: '开始',
          items: [
            { text: '简介', link: '/guide/introduction' },
            { text: '快速上手', link: '/guide/getting-started' },
            { text: '独立预览器', link: '/guide/preview' }
          ]
        },
        {
          text: '模板语法',
          items: [
            { text: '.mgv 语法', link: '/guide/syntax' },
            { text: '表达式', link: '/guide/expressions' },
            { text: '内置组件', link: '/guide/components' },
            { text: '主题与颜色', link: '/guide/theming' },
            { text: '静态资源', link: '/guide/assets' },
            { text: '快捷键', link: '/guide/shortcuts' }
          ]
        },
        {
          text: 'Go 集成',
          items: [
            { text: 'ViewModel 绑定', link: '/guide/viewmodel' },
            { text: 'Host 宿主注册表', link: '/guide/host' },
            { text: '自定义组件', link: '/guide/custom-components' }
          ]
        }
      ],
      '/reference/': [
        {
          text: '参考',
          items: [
            { text: 'Go API', link: '/reference/api' },
            { text: 'CLI 命令', link: '/reference/cli' },
            { text: '错误信息', link: '/reference/errors' }
          ]
        }
      ]
    },

    socialLinks: [
      { icon: 'github', link: 'https://github.com/xuejike/mygo-dsl' }
    ],

    outline: { label: '本页目录', level: [2, 3] },
    docFooter: { prev: '上一页', next: '下一页' },
    lastUpdatedText: '最后更新',
    returnToTopLabel: '回到顶部',
    sidebarMenuLabel: '菜单',
    darkModeSwitchLabel: '外观',
    lightModeSwitchTitle: '切换到浅色模式',
    darkModeSwitchTitle: '切换到深色模式',

    search: {
      provider: 'local',
      options: {
        translations: {
          button: { buttonText: '搜索文档', buttonAriaLabel: '搜索文档' },
          modal: {
            noResultsText: '无法找到相关结果',
            resetButtonTitle: '清除查询条件',
            footer: { selectText: '选择', navigateText: '切换', closeText: '关闭' }
          }
        }
      }
    },

    footer: {
      message: '基于 MIT 许可发布 · 构建于 <a href="https://github.com/egoist/mygo" target="_blank">mygo</a> 与 <a href="https://github.com/oneo-me/onevra" target="_blank">onevra</a>',
      copyright: 'Copyright © 2026 xuejike'
    }
  }
})
