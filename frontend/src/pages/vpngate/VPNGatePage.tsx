import { useState, useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import {
  Button,
  Table,
  Tag,
  Space,
  Typography,
  Alert,
  Spin,
  Tooltip,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { ReloadOutlined, GlobalOutlined } from '@ant-design/icons';

const { Title, Text } = Typography;

interface VPNGateServer {
  hostName: string;
  ip: string;
  countryLong: string;
  countryLongZH: string;
  countryShort: string;
  countryShortLower: string;
  numSessions: number;
  isp: string;
  asn: string;
  ipType: string;
  localPing: number;
  httpLatency: number;
  proto: string;
  port: string;
}

interface ListResponse {
  success: boolean;
  msg?: string;
  obj?: {
    servers: VPNGateServer[];
    lastFetchTime: string;
  };
}

function pingColor(ms: number): string {
  if (ms < 0) return 'default';
  if (ms < 80) return 'success';
  if (ms < 200) return 'warning';
  return 'error';
}

function pingLabel(ms: number): string {
  if (ms < 0) return '超时';
  return `${ms} ms`;
}

export default function VPNGatePage() {
  const { t } = useTranslation();

  const [servers, setServers] = useState<VPNGateServer[]>([]);
  const [lastFetchTime, setLastFetchTime] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [loaded, setLoaded] = useState(false);

  const basePath = (typeof window !== 'undefined' && window.X_UI_BASE_PATH) || '/';

  const fetchServers = useCallback(async (refresh: boolean) => {
    setLoading(true);
    setError('');
    try {
      const url = `${basePath}panel/api/vpngate/${refresh ? 'refresh' : 'list'}`;
      const resp = await fetch(url, {
        method: refresh ? 'POST' : 'GET',
        headers: { 'X-Requested-With': 'XMLHttpRequest' },
      });
      const data: ListResponse = await resp.json();
      if (!data.success) {
        setError(data.msg || t('pages.vpngate.fetchFailed'));
      } else {
        setServers(data.obj?.servers ?? []);
        setLastFetchTime(data.obj?.lastFetchTime ?? '');
        setLoaded(true);
      }
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : t('pages.vpngate.fetchFailed'));
    } finally {
      setLoading(false);
    }
  }, [basePath, t]);

  const columns: ColumnsType<VPNGateServer> = [
    {
      title: t('pages.vpngate.country'),
      key: 'country',
      width: 120,
      render: (_, r) => (
        <Space size={6}>
          <img
            src={`https://flagcdn.com/16x12/${r.countryShortLower}.png`}
            alt={r.countryShort}
            style={{ verticalAlign: 'middle' }}
          />
          <span>{r.countryLongZH || r.countryLong}</span>
        </Space>
      ),
    },
    {
      title: 'IP',
      dataIndex: 'ip',
      key: 'ip',
      width: 140,
      render: (ip: string) => <Text code>{ip}</Text>,
    },
    {
      title: t('pages.vpngate.proto'),
      key: 'proto',
      width: 90,
      render: (_, r) => (
        <Tag color={r.proto === 'tcp' ? 'blue' : 'purple'}>
          {r.proto.toUpperCase()}{r.port ? `:${r.port}` : ''}
        </Tag>
      ),
    },
    {
      title: t('pages.vpngate.ping'),
      key: 'ping',
      width: 90,
      sorter: (a, b) => {
        const av = a.localPing < 0 ? 999999 : a.localPing;
        const bv = b.localPing < 0 ? 999999 : b.localPing;
        return av - bv;
      },
      render: (_, r) => (
        <Tag color={pingColor(r.localPing)}>{pingLabel(r.localPing)}</Tag>
      ),
    },
    {
      title: t('pages.vpngate.httpLatency'),
      key: 'httpLatency',
      width: 110,
      sorter: (a, b) => {
        const av = a.httpLatency < 0 ? 999999 : a.httpLatency;
        const bv = b.httpLatency < 0 ? 999999 : b.httpLatency;
        return av - bv;
      },
      render: (_, r) => (
        <Tag color={pingColor(r.httpLatency)}>{pingLabel(r.httpLatency)}</Tag>
      ),
    },
    {
      title: t('pages.vpngate.sessions'),
      dataIndex: 'numSessions',
      key: 'numSessions',
      width: 80,
      sorter: (a, b) => b.numSessions - a.numSessions,
    },
    {
      title: t('pages.vpngate.ipType'),
      dataIndex: 'ipType',
      key: 'ipType',
      width: 90,
      render: (v: string) => (
        <Tag color={v === '住宅IP' ? 'green' : 'orange'}>{v}</Tag>
      ),
    },
    {
      title: 'ISP',
      dataIndex: 'isp',
      key: 'isp',
      ellipsis: true,
    },
  ];

  return (
    <div style={{ padding: '20px 24px' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16 }}>
        <GlobalOutlined style={{ fontSize: 20 }} />
        <Title level={4} style={{ margin: 0 }}>
          {t('pages.vpngate.title')}
        </Title>
        <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 12 }}>
          {lastFetchTime && (
            <Text type="secondary" style={{ fontSize: 12 }}>
              {t('pages.vpngate.lastFetch')}: {lastFetchTime}
            </Text>
          )}
          <Button
            icon={<ReloadOutlined />}
            onClick={() => fetchServers(!loaded)}
            loading={loading}
          >
            {loaded ? t('pages.vpngate.refresh') : t('pages.vpngate.fetch')}
          </Button>
        </div>
      </div>

      {error && (
        <Alert
          type="error"
          message={error}
          closable
          onClose={() => setError('')}
          style={{ marginBottom: 16 }}
        />
      )}

      {!loaded && !loading && (
        <Alert
          type="info"
          message={t('pages.vpngate.hint')}
          style={{ marginBottom: 16 }}
        />
      )}

      <Spin spinning={loading}>
        <Table
          dataSource={servers}
          columns={columns}
          rowKey="ip"
          size="small"
          scroll={{ x: 800 }}
          pagination={{ pageSize: 50, showSizeChanger: true }}
        />
      </Spin>
    </div>
  );
}
