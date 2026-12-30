import React from 'react';
import { App as AntdApp, ConfigProvider, Spin } from 'antd';
import enUS from 'antd/locale/en_US';
import zhCN from 'antd/locale/zh_CN';
import { MemoryRouter, Navigate, Route, Routes } from 'react-router-dom';
import { AdminLayout } from './components/AdminLayout';
import { BuildConsoleDrawer } from './components/BuildConsoleDrawer';
import { JobDetailDrawer } from './components/JobDetailDrawer';
import { TriggerBuildModal } from './components/TriggerBuildModal';
import { WorkbenchProvider, useWorkbench } from './context/WorkbenchContext';
import { BuildsQueuePage } from './pages/BuildsQueuePage';
import { ConnectionMcpPage } from './pages/ConnectionMcpPage';
import { DashboardPage } from './pages/DashboardPage';
import { JobsPage } from './pages/JobsPage';
import { NodesPage } from './pages/NodesPage';
import { buildAdminTheme } from './theme/theme';

const AppShell: React.FC = () => {
  const {
    ready,
    isDark,
    themeMode,
    themeTokens,
    locale,
    consoleTarget,
    closeBuildConsole,
    detailTarget,
    closeJobDetail,
    triggerTarget,
    openTriggerBuild,
    closeTriggerBuild,
    triggerRefresh,
  } = useWorkbench();

  const antdThemeConfig = buildAdminTheme(isDark, themeMode === 'auto' ? themeTokens : undefined);

  return (
    <ConfigProvider theme={antdThemeConfig} locale={locale === 'en' ? enUS : zhCN}>
      <AntdApp>
        {!ready ? (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', minHeight: '100vh' }}>
            <Spin size="large" />
          </div>
        ) : (
          <MemoryRouter initialEntries={['/']}>
            <Routes>
              <Route element={<AdminLayout />}>
                <Route path="/" element={<DashboardPage />} />
                <Route path="/jobs" element={<JobsPage />} />
                <Route path="/builds" element={<BuildsQueuePage />} />
                <Route path="/nodes" element={<NodesPage />} />
                <Route path="/mcp" element={<ConnectionMcpPage />} />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Route>
            </Routes>
            <BuildConsoleDrawer
              open={Boolean(consoleTarget)}
              fullName={consoleTarget?.fullName ?? null}
              number={consoleTarget?.number ?? null}
              onClose={closeBuildConsole}
            />
            <JobDetailDrawer
              open={Boolean(detailTarget)}
              fullName={detailTarget}
              onClose={closeJobDetail}
              onTrigger={(fn) => openTriggerBuild(fn)}
              onUpdated={triggerRefresh}
            />
            <TriggerBuildModal
              open={Boolean(triggerTarget)}
              fullName={triggerTarget}
              onClose={closeTriggerBuild}
              onTriggered={triggerRefresh}
            />
          </MemoryRouter>
        )}
      </AntdApp>
    </ConfigProvider>
  );
};

export const App: React.FC = () => (
  <WorkbenchProvider>
    <AppShell />
  </WorkbenchProvider>
);

export default App;
