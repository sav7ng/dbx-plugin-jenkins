import React from 'react';
import { Tag } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  FolderOutlined,
  MinusCircleOutlined,
  StopOutlined,
  SyncOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import type { LocaleKey } from '../i18n/messages';

export const BuildStatusTag: React.FC<{ status?: string; locale?: LocaleKey }> = ({ status, locale = 'zh-CN' }) => {
  const isEn = locale === 'en';
  const s = (status || 'NOT_BUILT').toUpperCase();
  switch (s) {
    case 'SUCCESS':
      return <Tag color="success" icon={<CheckCircleOutlined />}>{isEn ? 'Success' : '成功'}</Tag>;
    case 'FAILURE':
    case 'FAILED':
      return <Tag color="error" icon={<CloseCircleOutlined />}>{isEn ? 'Failure' : '失败'}</Tag>;
    case 'UNSTABLE':
      return <Tag color="warning" icon={<WarningOutlined />}>{isEn ? 'Unstable' : '不稳定'}</Tag>;
    case 'ABORTED':
    case 'CANCELLED':
      return <Tag color="default" icon={<StopOutlined />}>{isEn ? 'Aborted' : '已中止'}</Tag>;
    case 'BUILDING':
    case 'IN_PROGRESS':
      return <Tag color="processing" icon={<SyncOutlined spin />}>{isEn ? 'Running' : '构建中'}</Tag>;
    case 'DISABLED':
      return <Tag color="default" icon={<MinusCircleOutlined />}>{isEn ? 'Disabled' : '已禁用'}</Tag>;
    case 'FOLDER':
      return <Tag color="blue" icon={<FolderOutlined />}>{isEn ? 'Folder' : '文件夹'}</Tag>;
    default:
      return <Tag color="default">{isEn ? 'Not Built' : '未构建'}</Tag>;
  }
};
