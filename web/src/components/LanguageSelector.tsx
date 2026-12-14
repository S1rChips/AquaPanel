import React from 'react';
import { ChevronDown, Check, Globe as GlobeIcon } from 'lucide-react';
import { useI18n, supportedLanguages } from '../i18n';
import clsx from 'clsx';

export default function LanguageSelector() {
  const { language, setLanguage, t, isRTL } = useI18n();
  
  const currentLang = supportedLanguages.find(l => l.code === language) || supportedLanguages[0];
  
  return (
    <div className="relative">
      <button
        onClick={() => document.getElementById('lang-menu')?.classList.toggle('hidden')}
        className="flex items-center gap-2 rounded-xl border border-aqua-border bg-aqua-bg/60 px-3 py-2 text-sm text-aqua-text transition hover:border-aqua-primary/40"
        aria-label={t('common.language')}
        aria-expanded="false"
        aria-haspopup="true"
      >
        <GlobeIcon className="h-4 w-4" />
        <span className="hidden sm:inline">{currentLang.nativeName}</span>
        <ChevronDown className="h-3.5 w-3.5 text-aqua-muted" />
      </button>
      
      <div
        id="lang-menu"
        className="card-elevated absolute right-0 z-50 mt-2 w-40 hidden rounded-xl border border-aqua-border bg-aqua-surface p-1 shadow-xl"
        role="menu"
      >
        {supportedLanguages.map((lang) => (
          <button
            key={lang.code}
            onClick={() => setLanguage(lang.code)}
            role="menuitem"
            className={clsx(
              'flex w-full items-center gap-2 rounded-lg px-2.5 py-2 text-sm transition',
              language === lang.code
                ? 'bg-aqua-primary/10 text-aqua-primary'
                : 'text-aqua-text hover:bg-aqua-elevated'
            )}
            aria-selected={language === lang.code}
          >
            <span>{lang.nativeName}</span>
            {language === lang.code && <Check className="ml-auto h-4 w-4" />}
          </button>
        ))}
      </div>
    </div>
  );
}