// 界面文案：中英各一份，按宿主给的语言选。
export const messages = {
  zh: {
    title: '示例笔记',
    subtitle: '只读示例',
    group: '笔记',
    all: '全部笔记',
    colId: '编号',
    colTitle: '标题',
    colState: '状态',
    readable: '可读',
    emptyTitle: '还没有笔记',
    emptyText: '插件里没有可看的笔记。',
    failed: '读取失败，请稍后重试',
    retry: '重试',
  },
  en: {
    title: 'Sample notes',
    subtitle: 'Read-only sample',
    group: 'Notes',
    all: 'All notes',
    colId: 'ID',
    colTitle: 'Title',
    colState: 'Status',
    readable: 'Readable',
    emptyTitle: 'No notes yet',
    emptyText: 'The plugin has no notes to show.',
    failed: 'Could not load. Try again later.',
    retry: 'Retry',
  },
} as const

export type Lang = keyof typeof messages

export function pickLang(locale: string | undefined): Lang {
  return (locale ?? '').toLowerCase().startsWith('zh') ? 'zh' : 'en'
}
