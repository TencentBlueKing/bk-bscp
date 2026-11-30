import { localT } from '../i18n';
import type { TaskStatus } from '../types/process-operation-statistics';

export const STATUS_MAP: Record<TaskStatus, string> = {
  FAILURE: localT('失败'),
};

export const STATUS_THEME_MAP: Record<TaskStatus, string> = {
  FAILURE: 'danger',
};
