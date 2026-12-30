import { storeToRefs } from 'pinia';
import useUserStore from '../../store/user';

const PREF_PREFIX = 'bscp:pref:v1';

interface IPreferenceEnvelope<T> {
  v: number;
  value: T;
}

/**
 * 用户维度的本机偏好读写（localStorage，按租户 + 用户隔离）
 *
 * - key 含 tenant_id / username，避免同一浏览器切换账号时串号；
 *   tenant_id 可能为空（如本地/单租户环境），此时以 username 为主隔离；
 * - 带版本号 envelope，便于后续 schema 演进；
 * - 解析失败、隐私模式、配额不足时静默降级返回 undefined，不阻塞页面。
 * @param scene 场景标识（通常为页面/模块名）
 */
export default function useUserPreference(scene: string) {
  const { userInfo } = storeToRefs(useUserStore());

  const keyOf = (field: string): string => {
    const { tenant_id: tenantId, username } = userInfo.value;
    // 单租户/本地环境 tenant_id 可能为空，仅以 username 作为身份隔离依据即可
    if (!username) return '';
    return `${PREF_PREFIX}:${tenantId || ''}:${username}:${scene}:${field}`;
  };

  const read = <T>(field: string): T | undefined => {
    const key = keyOf(field);
    if (!key) return undefined;
    try {
      const raw = localStorage.getItem(key);
      if (raw === null) return undefined;
      const parsed = JSON.parse(raw) as IPreferenceEnvelope<T>;
      if (parsed && parsed.v === 1 && 'value' in parsed) {
        return parsed.value;
      }
      return undefined;
    } catch {
      return undefined;
    }
  };

  const write = <T>(field: string, value: T): void => {
    const key = keyOf(field);
    if (!key) return;
    try {
      const envelope: IPreferenceEnvelope<T> = { v: 1, value };
      localStorage.setItem(key, JSON.stringify(envelope));
    } catch {
      // 存储不可用时静默降级，不影响页面功能
    }
  };

  return { keyOf, read, write };
}
