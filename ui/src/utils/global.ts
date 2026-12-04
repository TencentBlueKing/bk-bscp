/**
 * index.html 注入的全局变量读取与类型归一。
 * 注入值均为字符串，统一在此转换，避免各组件重复解析。
 */

/** 读取 window 注入变量，缺失时返回空字符串 */
const readInjected = (key: string): string => String((window as any)?.[key] ?? '');

/** 用户管理是否使用 ESB（兼容 'true'/'TRUE'/带空白等写法） */
export const isUserManUseEsb = (): boolean => readInjected('USER_MAN_USE_ESB').trim().toLowerCase() === 'true';
