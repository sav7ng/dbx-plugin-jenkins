import React, { useEffect, useRef, useState } from 'react';
import { Tooltip, message } from 'antd';
import { CheckOutlined, CopyOutlined } from '@ant-design/icons';
import { copyText } from '../bridge/dbx';
import { useWorkbench } from '../context/WorkbenchContext';

interface CopyableIdProps {
  id: number | string;
  prefix?: string;
  asTag?: boolean;
}

export const CopyableId: React.FC<CopyableIdProps> = ({ id, prefix = '', asTag = false }) => {
  const { locale } = useWorkbench();
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<number | null>(null);
  const raw = String(id);
  const isEn = locale === 'en';

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
    };
  }, []);

  const handleCopy = async (e: React.MouseEvent<HTMLButtonElement>) => {
    e.stopPropagation();
    const ok = await copyText(raw);
    if (ok) {
      setCopied(true);
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
      timerRef.current = window.setTimeout(() => setCopied(false), 1400);
      message.success(isEn ? `Copied: ${raw}` : `已复制：${raw}`);
    } else {
      message.warning(isEn ? 'Copy failed' : '复制失败，请手动复制');
    }
  };

  return (
    <Tooltip title={copied ? (isEn ? 'Copied' : '已复制') : (isEn ? 'Click to copy' : '点击复制')}>
      <button
        type="button"
        onClick={(e) => void handleCopy(e)}
        aria-label={isEn ? `Copy ${raw}` : `复制 ${raw}`}
        className={`jk-copy-id tabular-nums mono-text${asTag ? ' jk-copy-id--tag' : ''}${copied ? ' jk-copy-id--copied' : ''}`}
      >
        <span>{`${prefix}${raw}`}</span>
        {copied ? (
          <CheckOutlined className="jk-copy-id-icon" style={{ color: '#16a34a' }} />
        ) : (
          <CopyOutlined className="jk-copy-id-icon" />
        )}
      </button>
    </Tooltip>
  );
};
