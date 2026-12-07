// sanal-dark-swept
// sanal-dark-swept-v2
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from '@/lib/api'

type Limit = { kullanim: number; limit: number }
export type Ozet = {
  alan_adi: string; sk: string; plan_adi: string; php_surum: string
  ipv4: string; ssl_aktif: boolean; ssl_bitis?: string
  disk_mb: Limit; trafik_mb: Limit; inode_kullanim: number; inode_limit: number
  db_sayisi: Limit; ftp_sayisi: Limit; eposta_sayi: Limit; domain_sayi: Limit
  dns_kayit: number; cron_is: number
  yedek_sayisi: number; yedek_mb: number
}

export default function DomainKaynakKart({ domainId }: { domainId: number | string }) {
  const { t } = useTranslation(['DomainKaynakKart', 'common'])
  const [ozet, setOzet] = useState<Ozet | null>(null)
  const [yuk, setYuk] = useState(true)

  function yukle() {
    setYuk(true)
    api.get<Ozet>(`/domains/${domainId}/kaynak`)
      .then(r => setOzet(r.data))
      .catch(() => setOzet(null))
      .finally(() => setYuk(false))
  }
  useEffect(yukle, [domainId])

  if (yuk) {
    return (
      <div className="ta-card p-5">
        <div className="h-5 bg-slate-100 dark:bg-slate-800 rounded w-32 mb-3 animate-pulse" />
        <div className="space-y-3">
          {[1, 2, 3, 4].map(i => (
            <div key={i} className="h-3 bg-slate-100 dark:bg-slate-800 rounded animate-pulse" />
          ))}
        </div>
      </div>
    )
  }
  if (!ozet) return null

  return (
    <div className="space-y-3">
      {/* Plan + Özet */}
      <div className="ta-card p-5">
        <div className="flex items-center justify-between mb-3">
          <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{t('DomainKaynakKart:plan_resources')}</h3>
          <button onClick={yukle} className="text-slate-400 dark:text-slate-500 hover:text-slate-700 dark:hover:text-slate-300" title={t('common:refresh')}>
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" strokeWidth={1.8}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        </div>

        <div className="mb-3 pb-3 border-b border-slate-100 dark:border-slate-800">
          <div className="text-[10px] uppercase tracking-wider text-slate-500 dark:text-slate-500 mb-0.5">{t('DomainKaynakKart:service_plan')}</div>
          <div className="text-sm font-semibold text-slate-900 dark:text-slate-100">{ozet.plan_adi}</div>
        </div>

        <KotaUyariBanner diskK={ozet.disk_mb.kullanim} diskL={ozet.disk_mb.limit} inoK={ozet.inode_kullanim} inoL={ozet.inode_limit} />

        <Bar etiket={t('DomainKaynakKart:disk')} k={ozet.disk_mb.kullanim} l={ozet.disk_mb.limit} birim="MB" renk="indigo" />
        <Bar etiket={t('DomainKaynakKart:inode')} k={ozet.inode_kullanim} l={ozet.inode_limit} birim={t('DomainKaynakKart:unit_inode')} renk="cyan" />
        <Bar etiket={t('DomainKaynakKart:traffic_monthly')} k={ozet.trafik_mb.kullanim} l={ozet.trafik_mb.limit} birim="MB" renk="sky" />
        <Bar etiket={t('DomainKaynakKart:database')} k={ozet.db_sayisi.kullanim} l={ozet.db_sayisi.limit} birim="DB" renk="emerald" />
        <Bar etiket={t('DomainKaynakKart:ftp_account')} k={ozet.ftp_sayisi.kullanim} l={ozet.ftp_sayisi.limit} birim={t('DomainKaynakKart:unit_account')} renk="amber" />
        <Bar etiket={t('DomainKaynakKart:mail_box')} k={ozet.eposta_sayi.kullanim} l={ozet.eposta_sayi.limit} birim={t('DomainKaynakKart:unit_box')} renk="rose" />
        <Bar etiket={t('DomainKaynakKart:domain_count')} k={ozet.domain_sayi.kullanim} l={ozet.domain_sayi.limit} birim={t('DomainKaynakKart:unit_domain')} renk="violet" />
      </div>

      {/* Yapılandırma Özeti */}
      <div className="ta-card p-5">
        <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100 mb-3">{t('DomainKaynakKart:configuration')}</h3>
        <Sat e={t('DomainKaynakKart:ip_address')} d={ozet.ipv4 || '—'} mono />
        <Sat e={t('DomainKaynakKart:system_user')} d={ozet.sk} mono />
        <Sat e={t('DomainKaynakKart:file_path')} d={`/home/${ozet.sk}/public_html`} mono />
        <Sat e={t('DomainKaynakKart:php_version')}
          d={<span><span className="font-mono font-medium text-slate-800 dark:text-slate-200">PHP {ozet.php_surum}</span></span>}
        />
        <Sat e={t('DomainKaynakKart:ssl_tls')}
          d={
            ozet.ssl_aktif
              ? <span className="flex items-center gap-1.5">
                  <span className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
                  <span className="text-emerald-700 dark:text-emerald-300 text-xs font-medium">{t('DomainKaynakKart:active')}</span>
                  {ozet.ssl_bitis && <span className="text-slate-400 dark:text-slate-500 text-[10px]">→ {ozet.ssl_bitis}</span>}
                </span>
              : <span className="flex items-center gap-1.5">
                  <span className="w-1.5 h-1.5 rounded-full bg-slate-300" />
                  <span className="text-slate-500 dark:text-slate-500 text-xs">{t('DomainKaynakKart:none')}</span>
                </span>
          }
        />
      </div>

      {/* İlave Sayaclar */}
      <div className="ta-card p-5">
        <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100 mb-3">{t('DomainKaynakKart:counters')}</h3>
        <div className="grid grid-cols-2 gap-y-2 gap-x-3">
          <Mini etiket={t('DomainKaynakKart:dns_records')} deger={ozet.dns_kayit} />
          <Mini etiket={t('DomainKaynakKart:cron_jobs')} deger={ozet.cron_is} />
          <Mini etiket={t('DomainKaynakKart:backup')} deger={ozet.yedek_sayisi} />
          <Mini etiket={t('DomainKaynakKart:backup_size')} deger={`${ozet.yedek_mb} MB`} />
        </div>
      </div>
    </div>
  )
}

// ----- helpers -----
function KotaUyariBanner({ diskK, diskL, inoK, inoL }: { diskK: number; diskL: number; inoK: number; inoL: number }) {
  const { t } = useTranslation(['DomainKaynakKart'])
  const diskPct = diskL > 0 ? Math.round((diskK / diskL) * 100) : 0
  const inoPct = inoL > 0 ? Math.round((inoK / inoL) * 100) : 0
  const kritik = diskPct >= 95 || inoPct >= 95
  const uyari = !kritik && (diskPct >= 80 || inoPct >= 80)
  if (!kritik && !uyari) return null

  const mesajlar: string[] = []
  if (inoPct >= 95) mesajlar.push(t('DomainKaynakKart:quota_inode_critical', { pct: inoPct }))
  else if (inoPct >= 80) mesajlar.push(t('DomainKaynakKart:quota_inode_warning', { pct: inoPct }))
  if (diskPct >= 95) mesajlar.push(t('DomainKaynakKart:quota_disk_critical', { pct: diskPct }))
  else if (diskPct >= 80) mesajlar.push(t('DomainKaynakKart:quota_disk_warning', { pct: diskPct }))

  return (
    <div className={`mb-3 px-3 py-2 rounded-lg text-xs font-medium space-y-0.5 ${
      kritik
        ? 'bg-red-50 dark:bg-red-900/25 text-red-700 dark:text-red-300 border border-red-200 dark:border-red-800/50'
        : 'bg-amber-50 dark:bg-amber-900/25 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-800/50'
    }`}>
      {mesajlar.map((m, i) => <div key={i}>{m}</div>)}
    </div>
  )
}

// Canlı gradient bar'lar. Sınırsız (limit=0) durumda soluk 8% stub yerine
// sağa doğru sönümlenen tam-genişlik gradient → "sınırsız/akan" hissi (canlı).
function Bar({ etiket, k, l, birim, renk }: { etiket: string; k: number; l: number; birim: string; renk: string }) {
  const sinirsiz = l === 0
  const oran = sinirsiz ? 0 : Math.min(100, Math.round((k / l) * 100))
  const grad: Record<string, string> = {
    indigo:  'from-indigo-400 to-indigo-600',
    sky:     'from-sky-400 to-sky-600',
    emerald: 'from-emerald-400 to-emerald-600',
    cyan:    'from-cyan-400 to-cyan-600',
    amber:   'from-amber-400 to-amber-600',
    rose:    'from-rose-400 to-rose-600',
    violet:  'from-violet-400 to-violet-600',
  }
  const fill = oran >= 90 ? 'from-red-400 to-red-600' : (oran >= 75 ? 'from-amber-400 to-amber-600' : (grad[renk] || 'from-slate-400 to-slate-600'))
  const fade = 'linear-gradient(to right, black 0%, black 35%, transparent 96%)'
  return (
    <div className="mb-3 last:mb-0">
      <div className="flex items-baseline justify-between mb-1">
        <span className="text-xs font-medium text-slate-600 dark:text-slate-300">{etiket}</span>
        <span className="text-[11px] font-mono text-slate-500 dark:text-slate-400">
          {sinirsiz
            ? <><span className="text-slate-700 dark:text-slate-200 font-semibold">{fmt(k)}</span> {birim} · <span className="text-emerald-500 font-bold">∞</span></>
            : <><span className="text-slate-700 dark:text-slate-200 font-semibold">{fmt(k)}</span> / {fmt(l)} {birim}</>
          }
        </span>
      </div>
      <div className="h-2 rounded-full bg-slate-100 dark:bg-slate-700/50 overflow-hidden">
        {sinirsiz ? (
          <div
            className={`h-full rounded-full bg-gradient-to-r ${grad[renk] || 'from-slate-400 to-slate-600'}`}
            style={{ width: '100%', maskImage: fade, WebkitMaskImage: fade }}
          />
        ) : (
          <div className={`h-full rounded-full bg-gradient-to-r ${fill}`} style={{ width: Math.max(oran, 3) + '%' }} />
        )}
      </div>
    </div>
  )
}
function fmt(n: number) {
  if (n >= 1024) return (n / 1024).toFixed(1) + 'k'
  return String(n)
}
function Sat({ e, d, mono }: { e: string; d: any; mono?: boolean }) {
  return (
    <div className="flex items-center justify-between py-1.5 border-b border-slate-50 dark:border-slate-800 last:border-0">
      <span className="text-xs text-slate-500 dark:text-slate-500">{e}</span>
      <span className={`text-xs text-slate-700 dark:text-slate-300 text-right ${mono ? 'font-mono' : ''} max-w-[60%] truncate`} title={typeof d === 'string' ? d : undefined}>{d}</span>
    </div>
  )
}
function Mini({ etiket, deger }: { etiket: string; deger: number | string }) {
  return (
    <div>
      <div className="text-[10px] uppercase tracking-wider text-slate-500 dark:text-slate-500">{etiket}</div>
      <div className="text-sm font-mono font-medium text-slate-800 dark:text-slate-200">{deger}</div>
    </div>
  )
}
