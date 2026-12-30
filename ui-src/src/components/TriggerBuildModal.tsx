import React, { useEffect, useState } from 'react';
import { Alert, Empty, Form, Input, Modal, Select, Spin, Switch, Tag, Typography, message } from 'antd';
import { PlayCircleOutlined } from '@ant-design/icons';
import { invokeRPC } from '../bridge/dbx';
import { useWorkbench } from '../context/WorkbenchContext';
import type { ParameterDef, TriggerResult } from '../types/jenkins';

interface TriggerBuildModalProps {
  open: boolean;
  fullName: string | null;
  onClose: () => void;
  onTriggered?: (res: TriggerResult) => void;
}

export const TriggerBuildModal: React.FC<TriggerBuildModalProps> = ({
  open,
  fullName,
  onClose,
  onTriggered,
}) => {
  const { connectionId, locale } = useWorkbench();
  const isEn = locale === 'en';
  const [form] = Form.useForm<Record<string, string | boolean | number | undefined>>();
  const [loadingParams, setLoadingParams] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [params, setParams] = useState<ParameterDef[]>([]);
  const [loadError, setLoadError] = useState('');

  useEffect(() => {
    if (!open || !fullName || !connectionId) return;
    setLoadingParams(true);
    setLoadError('');
    setParams([]);
    form.resetFields();

    invokeRPC<{ items: ParameterDef[] }>('jenkins/jobs/parameters', { connectionId, fullName })
      .then((res) => {
        const list = res.items || [];
        setParams(list);
        const defaults: Record<string, string | boolean | number | undefined> = {};
        for (const p of list) {
          if (p.type === 'boolean') {
            defaults[p.name] = Boolean(p.defaultValue);
          } else if (p.type === 'choice' && p.choices?.length) {
            defaults[p.name] = p.defaultValue ?? p.choices[0];
          } else if (p.type !== 'password' && p.defaultValue !== undefined) {
            defaults[p.name] = String(p.defaultValue);
          }
        }
        form.setFieldsValue(defaults);
      })
      .catch((err) => setLoadError(err instanceof Error ? err.message : String(err)))
      .finally(() => setLoadingParams(false));
  }, [open, fullName, connectionId, form]);

  const handleSubmit = async () => {
    if (!fullName || !connectionId) return;
    try {
      const values = await form.validateFields();
      const parameters: Record<string, string> = {};
      for (const p of params) {
        const val = values[p.name];
        if (val === undefined || val === null) continue;
        parameters[p.name] = p.type === 'boolean' ? String(Boolean(val)) : String(val);
      }
      setSubmitting(true);
      const res = await invokeRPC<TriggerResult>('jenkins/jobs/trigger', {
        connectionId,
        fullName,
        parameters,
      });
      message.success(
        isEn
          ? `Build queued${res.queueId ? ` (#${res.queueId})` : ''}`
          : `构建已入队${res.queueId ? `（队列 #${res.queueId}）` : ''}`,
      );
      onTriggered?.(res);
      onClose();
    } catch (err) {
      if (err && typeof err === 'object' && 'errorFields' in err) return;
      message.error(err instanceof Error ? err.message : String(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      open={open}
      onCancel={onClose}
      onOk={() => void handleSubmit()}
      confirmLoading={submitting}
      destroyOnClose
      width={560}
      okText={isEn ? 'Trigger Build' : '立即触发构建'}
      cancelText={isEn ? 'Cancel' : '取消'}
      okButtonProps={{ icon: <PlayCircleOutlined />, disabled: loadingParams }}
      title={
        <span>
          {isEn ? 'Trigger Build: ' : '触发构建：'}
          <span className="mono-text">{fullName || '-'}</span>
        </span>
      }
    >
      {loadError && <Alert type="warning" showIcon message={loadError} style={{ marginBottom: 12 }} />}
      {loadingParams ? (
        <div style={{ textAlign: 'center', padding: '28px 0' }}>
          <Spin tip={isEn ? 'Loading parameters...' : '正在读取任务参数...'} />
        </div>
      ) : params.length === 0 ? (
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={
            isEn
              ? 'This job takes no parameters. Click "Trigger Build" to start immediately.'
              : '该任务无参数定义，点击「立即触发构建」将直接入队执行。'
          }
        />
      ) : (
        <Form form={form} layout="vertical">
          {params.map((p) => (
            <Form.Item
              key={p.name}
              name={p.name}
              valuePropName={p.type === 'boolean' ? 'checked' : 'value'}
              label={
                <span>
                  <span className="mono-text">{p.name}</span>{' '}
                  <Tag style={{ marginLeft: 4, fontSize: 10 }}>{p.type}</Tag>
                </span>
              }
              extra={p.description ? <Typography.Text type="secondary" style={{ fontSize: 12 }}>{p.description}</Typography.Text> : undefined}
            >
              {p.type === 'boolean' ? (
                <Switch />
              ) : p.type === 'choice' ? (
                <Select options={(p.choices || []).map((c) => ({ label: c, value: c }))} />
              ) : p.type === 'text' ? (
                <Input.TextArea rows={3} />
              ) : p.type === 'password' ? (
                <Input.Password placeholder={isEn ? 'Sensitive value (redacted)' : '敏感参数（提交后自动掩码）'} />
              ) : (
                <Input />
              )}
            </Form.Item>
          ))}
        </Form>
      )}
    </Modal>
  );
};
