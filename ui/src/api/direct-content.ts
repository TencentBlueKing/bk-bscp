// 文件内容由浏览器直连存储（bkrepo）上传下载，接口只返回临时链接，不经过网关传输文件内容
import BkMessage from 'bkui-vue/lib/message';
import http from '../request';
import { localT } from '../i18n';

// 页面变量是模板渲染出来的字符串
export const isContentDirectAccess = () => String((window as any).CONTENT_DIRECT_ACCESS) === 'true';

// 内容归属：服务下的配置项传 appId，模板空间下的模板传 templateSpaceId
export interface IContentScope {
  appId?: number;
  templateSpaceId?: number;
}

interface IUploadTarget {
  exists?: boolean;
  transfer_id?: string;
  upload_url: string;
  method: string;
  headers: Record<string, string>;
  expire_seconds: number;
}

// bkrepo 返回的"节点已存在"错误码，内容由 sha256 定位，已存在等同于上传成功
const BKREPO_NODE_EXISTS = 251012;
// 页面使用的下载链接有效期，链接只能用 1 次，拿到后立即下载
const DOWNLOAD_URL_EXPIRE_SECONDS = 300;

const scopeHeaders = (scope: IContentScope) => {
  if (scope.appId) {
    return { 'X-Bscp-App-Id': scope.appId };
  }
  return { 'X-Bscp-Template-Space-Id': scope.templateSpaceId };
};

const storageError = (detail: string) => {
  const message = `${localT('存储访问失败')}: ${detail}`;
  BkMessage({ theme: 'error', message, ellipsisLine: 3 });
  return new Error(message);
};

// 访问存储不能用共享的 http 实例：它带 Cookie 和自定义请求头，会把登录态发给存储
const fetchFromStorage = async (url: string) => {
  let resp: Response;
  try {
    resp = await fetch(url, { credentials: 'omit' });
  } catch (e) {
    throw storageError(String(e));
  }
  if (!resp.ok) {
    throw storageError(`${resp.status} ${resp.statusText}`);
  }
  return resp;
};

const bkrepoErrorCode = (xhr: XMLHttpRequest) => {
  try {
    return JSON.parse(xhr.responseText).code;
  } catch {
    return undefined;
  }
};

// 用 XHR 上传，fetch 拿不到上传进度
export const putToStorage = (target: IUploadTarget, data: Blob, progress?: Function) =>
  new Promise<void>((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open(target.method || 'PUT', target.upload_url);
    xhr.withCredentials = false;
    Object.entries(target.headers || {}).forEach(([key, value]) => xhr.setRequestHeader(key, value));
    xhr.upload.onprogress = (event) => {
      if (progress && event.lengthComputable) {
        progress(Math.round((event.loaded * 100) / event.total));
      }
    };
    xhr.onload = () => {
      if ((xhr.status >= 200 && xhr.status < 300) || bkrepoErrorCode(xhr) === BKREPO_NODE_EXISTS) {
        resolve();
        return;
      }
      reject(storageError(`${xhr.status} ${xhr.responseText || xhr.statusText}`));
    };
    xhr.onerror = () => reject(storageError(localT('网络异常')));
    xhr.send(data);
  });

const toBlob = (data: string | Blob) => (typeof data === 'string' ? new Blob([data]) : data);

/**
 * 下载配置内容：申请临时链接后直接从存储读取
 * @param isBlob 是否返回二进制，否则返回文本
 */
export const directDownloadContent = async (
  bizId: string,
  scope: IContentScope,
  signature: string,
  isBlob = false,
): Promise<string | Blob> => {
  const res = await http.get(`/biz/${bizId}/content/download_url`, {
    headers: { ...scopeHeaders(scope), 'X-Bkapi-File-Content-Id': signature },
    params: { expire_seconds: DOWNLOAD_URL_EXPIRE_SECONDS },
  });
  const resp = await fetchFromStorage(res.data.download_url);
  return isBlob ? resp.blob() : resp.text();
};

/**
 * 上传配置内容：申请链接 → 直传存储（内容已存在时跳过）→ 服务端校验 sha256
 * @returns 内容元数据，与原上传接口的返回一致
 */
export const directUploadContent = async (
  bizId: string,
  scope: IContentScope,
  data: string | Blob,
  signature: string,
  progress?: Function,
) => {
  const blob = toBlob(data);
  const headers = scopeHeaders(scope);
  const res = await http.post(
    `/biz/${bizId}/content/upload_url`,
    { kind: 'content', sign: signature, byte_size: blob.size },
    { headers },
  );
  const target: IUploadTarget = res.data;
  if (target.exists) {
    progress?.(100);
  } else {
    await putToStorage(target, blob, progress);
  }
  const confirm = await http.post(`/biz/${bizId}/content/upload/confirm`, { sign: signature }, { headers });
  return confirm.data;
};

/**
 * 导入压缩包：直传到中转仓库后，由 submit 按 transfer_id 调用 import_by_transfer 接口
 * @returns submit 的返回，与原导入接口一致
 */
export const directImportFile = async <T>(
  bizId: string,
  scope: IContentScope,
  file: File,
  progress: Function,
  submit: (transferId: string) => Promise<T>,
) => {
  const res = await http.post(
    `/biz/${bizId}/content/upload_url`,
    { kind: 'transfer', byte_size: file.size, file_name: file.name },
    { headers: scopeHeaders(scope) },
  );
  const target: IUploadTarget = res.data;
  await putToStorage(target, file, progress);
  return submit(target.transfer_id as string);
};

/**
 * 导出压缩包：export_url 接口打包到中转仓库并返回临时链接，从存储读取文件
 * @param target export_url 接口的返回
 */
export const fetchExportFile = async (target: { download_url: string; file_name: string }) => {
  const resp = await fetchFromStorage(target.download_url);
  return { blob: await resp.blob(), fileName: target.file_name };
};

// 跨域链接上 <a download> 的文件名不生效，先读成 Blob 再保存
export const saveBlob = (blob: Blob, fileName: string) => {
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  link.click();
  URL.revokeObjectURL(url);
};
