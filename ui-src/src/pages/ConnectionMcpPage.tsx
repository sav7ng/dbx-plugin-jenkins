import React, { useMemo, useState } from 'react';
import { Button, Card, Descriptions, Flex, Input, Select, Space, Table, Tag, Typography, message } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { ReloadOutlined, SafetyCertificateOutlined, SearchOutlined } from '@ant-design/icons';
import { CopyableId } from '../components/CopyableId';
import { PageHeader } from '../components/PageHeader';
import { useWorkbench } from '../context/WorkbenchContext';
import { SPACE } from '../theme/theme';

interface McpToolRow {
  toolset: string;
  name: string;
  access: 'read' | 'write' | 'full';
  descZh: string;
  descEn: string;
}

const MCP_TOOLS: McpToolRow[] = [
  { toolset: 'dashboard', name: 'get_jenkins_overview', access: 'read', descZh: '集群版本、停机态、任务与节点概览', descEn: 'Controller, job, node & queue overview' },
  { toolset: 'dashboard', name: 'list_views', access: 'read', descZh: '列出 Jenkins 视图', descEn: 'List Jenkins views' },
  { toolset: 'jobs', name: 'list_jobs', access: 'read', descZh: '按视图/Folder 浏览或有界递归搜索任务', descEn: 'Browse/search nested jobs & folders' },
  { toolset: 'jobs', name: 'get_job', access: 'read', descZh: '任务详情、参数与最近 20 次构建', descEn: 'Job detail, params & last 20 builds' },
  { toolset: 'jobs', name: 'get_job_parameters', access: 'read', descZh: '获取标准化参数定义 Schema', descEn: 'Get normalized parameter schema' },
  { toolset: 'jobs', name: 'trigger_build', access: 'write', descZh: '触发无参或参数化构建返回 queueId', descEn: 'Trigger build & return queueId' },
  { toolset: 'jobs', name: 'enable_job', access: 'write', descZh: '启用任务', descEn: 'Enable a disabled job' },
  { toolset: 'jobs', name: 'disable_job', access: 'write', descZh: '禁用任务', descEn: 'Disable a job' },
  { toolset: 'jobs', name: 'delete_job', access: 'full', descZh: '永久删除任务（高危）', descEn: 'Permanently delete a job' },
  { toolset: 'builds', name: 'list_builds', access: 'read', descZh: '切片分页获取构建历史', descEn: 'List recent builds with range slicing' },
  { toolset: 'builds', name: 'get_build', access: 'read', descZh: '构建详情、变更集与脱敏参数', descEn: 'Build detail, commits & masked params' },
  { toolset: 'builds', name: 'get_build_stages', access: 'read', descZh: '获取 Pipeline wfapi 阶段状态', descEn: 'Get Pipeline wfapi stages' },
  { toolset: 'builds', name: 'get_build_log', access: 'read', descZh: 'progressiveText 增量控制台日志', descEn: 'Progressive console log chunk' },
  { toolset: 'builds', name: 'get_build_artifacts', access: 'read', descZh: '获取构建归档产物列表', descEn: 'List archived build artifacts' },
  { toolset: 'builds', name: 'stop_build', access: 'write', descZh: '停止/终止运行中构建', descEn: 'Stop, term, or kill a running build' },
  { toolset: 'builds', name: 'delete_build', access: 'full', descZh: '删除指定构建记录（高危）', descEn: 'Delete a build record' },
  { toolset: 'queue', name: 'list_queue', access: 'read', descZh: '查看构建队列及等待原因', descEn: 'List build queue & wait reasons' },
  { toolset: 'queue', name: 'cancel_queue_item', access: 'write', descZh: '取消排队中的构建项', descEn: 'Cancel a queued build item' },
  { toolset: 'nodes', name: 'list_nodes', access: 'read', descZh: '查询节点与执行器负载', descEn: 'List nodes & executor utilization' },
  { toolset: 'nodes', name: 'check_node_health', access: 'read', descZh: '按标签/节点校验健康门禁', descEn: 'Release gate node health check' },
  { toolset: 'nodes', name: 'toggle_node_offline', access: 'write', descZh: '临时下线/恢复上线节点', descEn: 'Toggle node temporarily offline/online' },
  { toolset: 'release', name: 'get_release_readiness', access: 'read', descZh: '发版前原子就绪度检查（控制器/任务/节点）', descEn: 'Atomic pre-release readiness gate' },
  { toolset: 'release', name: 'trigger_build_and_wait', access: 'write', descZh: '触发构建并等待终态（含阶段与日志尾）', descEn: 'Trigger & wait with stages and log tail' },
  { toolset: 'release', name: 'batch_trigger_builds', access: 'write', descZh: '多服务波次批量触发（串/并行 + failFast）', descEn: 'Wave-based batch trigger orchestration' },
];

export const ConnectionMcpPage: React.FC = () => {
  const { locale, status, reconnect } = useWorkbench();
  const isEn = locale === 'en';
  const [testing, setTesting] = useState(false);
  const [toolSearch, setToolSearch] = useState('');
  const [toolsetFilter, setToolsetFilter] = useState('all');

  const filteredTools = useMemo(() => {
    const q = toolSearch.trim().toLowerCase();
    return MCP_TOOLS.filter((row) => {
      if (toolsetFilter !== 'all' && row.toolset !== toolsetFilter) return false;
      if (!q) return true;
      return (
        row.name.toLowerCase().includes(q) ||
        row.descZh.toLowerCase().includes(q) ||
        row.descEn.toLowerCase().includes(q)
      );
    });
  }, [toolSearch, toolsetFilter]);

  const handleReconnect = async () => {
    setTesting(true);
    try {
      await reconnect();
      message.success(isEn ? 'Connection verified' : '连接校验成功');
    } catch (err) {
      message.error(err instanceof Error ? err.message : String(err));
    } finally {
      setTesting(false);
    }
  };

  const columns: ColumnsType<McpToolRow> = [
    {
      title: 'Toolset',
      dataIndex: 'toolset',
      width: 110,
      render: (v) => <Tag>{v}</Tag>,
    },
    {
      title: isEn ? 'External Tool Name' : '外部 MCP 工具名',
      dataIndex: 'name',
      width: 310,
      render: (v) => <CopyableId id={`dbx_jenkins__${v}`} />,
    },
    {
      title: isEn ? 'Access' : '权限',
      dataIndex: 'access',
      width: 90,
      render: (a: McpToolRow['access']) => (
        <Tag color={a === 'full' ? 'error' : a === 'write' ? 'warning' : 'success'}>{a}</Tag>
      ),
    },
    {
      title: isEn ? 'Description' : '说明',
      render: (_, r) => (isEn ? r.descEn : r.descZh),
    },
  ];

  return (
    <Flex vertical gap={SPACE.sm}>
      <PageHeader
        title={isEn ? 'Connection & MCP Bridge' : '连接诊断与 MCP 能力'}
        subtitle={isEn ? 'Inspect active Jenkins session diagnostics and all 24 MCP tools exposed to AI clients & Release Manager.' : '查看当前 Jenkins 连接诊断状态与暴露给外部 AI / Release Manager 控制者插件的 24 个 MCP 工具。'}
        extra={
          <Button icon={<ReloadOutlined spin={testing} />} onClick={() => void handleReconnect()}>
            {isEn ? 'Re-verify Connection' : '重新校验连接'}
          </Button>
        }
      />

      <Card
        title={
          <Space>
            <SafetyCertificateOutlined />
            <span>{isEn ? 'Connection Diagnostics' : '连接与安全诊断'}</span>
          </Space>
        }
        bordered
      >
        <Descriptions bordered size="small" column={{ xs: 1, sm: 2, lg: 3 }}>
          <Descriptions.Item label="Base URL">
            <span className="mono-text">{status?.baseUrl || '-'}</span>
          </Descriptions.Item>
          <Descriptions.Item label={isEn ? 'Username' : '用户名'}>
            <span className="mono-text">{status?.username || 'anonymous'}</span>
          </Descriptions.Item>
          <Descriptions.Item label={isEn ? 'Auth Mode' : '认证模式'}>
            <Tag color="blue">{status?.authMode || '-'}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Jenkins Version">
            <span className="tabular-nums">{status?.jenkinsVersion || '-'}</span>
          </Descriptions.Item>
          <Descriptions.Item label="CSRF Crumb">
            <Tag color={status?.crumbEnabled ? 'success' : 'default'}>
              {status?.authMode === 'api_token'
                ? (isEn ? 'Exempt (API Token)' : '免 Crumb（API Token）')
                : status?.crumbEnabled
                  ? (isEn ? 'Enabled' : '已启用')
                  : (isEn ? 'Disabled / N/A' : '未启用')}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Quieting Down">
            <Tag color={status?.quietingDown ? 'warning' : 'success'}>
              {status?.quietingDown ? (isEn ? 'Maintenance' : '维护中') : (isEn ? 'Normal' : '正常')}
            </Tag>
          </Descriptions.Item>
        </Descriptions>
      </Card>

      <Card
        title={isEn ? 'MCP Tool Directory (6 Toolsets · 24 Tools)' : 'MCP 工具矩阵（6 Toolsets · 24 Tools）'}
        extra={
          <Space size={8} wrap>
            <Select
              size="small"
              style={{ width: 130 }}
              value={toolsetFilter}
              onChange={setToolsetFilter}
              options={[
                { label: isEn ? 'All toolsets' : '全部工具组', value: 'all' },
                { label: 'dashboard', value: 'dashboard' },
                { label: 'jobs', value: 'jobs' },
                { label: 'builds', value: 'builds' },
                { label: 'queue', value: 'queue' },
                { label: 'nodes', value: 'nodes' },
                { label: 'release', value: 'release' },
              ]}
            />
            <Input
              allowClear
              size="small"
              style={{ width: 200 }}
              prefix={<SearchOutlined />}
              placeholder={isEn ? 'Filter tools...' : '搜索工具名 / 描述...'}
              value={toolSearch}
              onChange={(e) => setToolSearch(e.target.value)}
            />
          </Space>
        }
        bordered
      >
        <Table
          size="small"
          rowKey="name"
          pagination={false}
          dataSource={filteredTools}
          columns={columns}
          scroll={{ x: 760 }}
        />
      </Card>

      <Card title={isEn ? 'Release Manager Orchestration Flow' : '发版编排控制者（Release Manager）串联示例'} bordered>
        <Typography.Paragraph style={{ marginBottom: 0 }}>
          {isEn
            ? 'Recommended release sequence across DBX plugins: 1) Call dbx_jenkins__get_release_readiness to verify controller and executors → 2) Run SQL / Nacos config updates → 3) Call dbx_jenkins__batch_trigger_builds or dbx_jenkins__trigger_build_and_wait to build/deploy → 4) Verify XXL-JOB health & update ZenTao task status.'
            : '推荐跨插件发版串联链路：1) 调用 dbx_jenkins__get_release_readiness 完成控制器/任务/节点门禁检查 → 2) 执行 SQL 变更与 Nacos 配置发布 → 3) 调用 dbx_jenkins__batch_trigger_builds 或 dbx_jenkins__trigger_build_and_wait 触发波次构建并回收阶段与日志尾 → 4) 校验 XXL-JOB 调度状态并回写禅道任务进度。'}
        </Typography.Paragraph>
      </Card>
    </Flex>
  );
};
