import { createContext, useContext, useState, useEffect, ReactNode } from 'react';

type Language = 'en' | 'fa' | 'zh';

interface TranslationMessages {
  [key: string]: any;
}

interface I18nContextType {
  language: Language;
  setLanguage: (lang: Language) => void;
  t: (key: string, params?: Record<string, string | number>) => string;
  isRTL: boolean;
}

const I18nContext = createContext<I18nContextType | undefined>(undefined);

let translationsCache: Record<Language, TranslationMessages> = {
  en: {},
  fa: {},
  zh: {}
};

async function loadTranslations(lang: Language): Promise<TranslationMessages> {
  if (Object.keys(translationsCache[lang]).length > 0) {
    return translationsCache[lang];
  }
  
  try {
    const response = await fetch(`/i18n/${lang}.json`);
    if (response.ok) {
      const data = await response.json();
      translationsCache[lang] = data;
      return data;
    }
  } catch (error) {
    console.error(`Failed to load translations for ${lang}:`, error);
  }
  
  // Fallback to English
  if (lang !== 'en') {
    return loadTranslations('en');
  }
  
  return {};
}

function getNestedValue(obj: any, path: string): any {
  return path.split('.').reduce((current, key) => current?.[key], obj);
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [language, setLanguageState] = useState<Language>(() => {
    if (typeof window !== 'undefined') {
      const saved = localStorage.getItem('language') as Language;
      if (saved && ['en', 'fa', 'zh'].includes(saved)) {
        return saved;
      }
      // Detect browser language
      const browserLang = navigator.language.slice(0, 2);
      if (['en', 'fa', 'zh'].includes(browserLang)) {
        return browserLang as Language;
      }
    }
    return 'en';
  });
  
  const [translations, setTranslations] = useState<TranslationMessages>({});
  const [isLoading, setIsLoading] = useState(true);
  
  const isRTL = language === 'fa';
  
  useEffect(() => {
    const load = async () => {
      setIsLoading(true);
      const data = await loadTranslations(language);
      setTranslations(data);
      setIsLoading(false);
      
      // Update document direction for RTL
      document.documentElement.dir = isRTL ? 'rtl' : 'ltr';
      document.documentElement.lang = language;
    };
    
    load();
  }, [language, isRTL]);
  
  const setLanguage = (lang: Language) => {
    setLanguageState(lang);
    localStorage.setItem('language', lang);
  };
  
  const t = (key: string, params?: Record<string, string | number>): string => {
    let value = getNestedValue(translations, key);
    
    if (value === undefined) {
      // Fallback to English if not found
      const enTranslations = translationsCache.en;
      value = getNestedValue(enTranslations, key);
    }
    
    if (value === undefined) {
      return key; // Return key if not found
    }
    
    // Replace parameters
    if (params && typeof value === 'string') {
      return Object.entries(params).reduce(
        (str, [key, val]) => str.replace(new RegExp(`\\{${key}\\}`, 'g'), String(val)),
        value
      );
    }
    
    return value;
  };
  
  if (isLoading) {
    return (
      <div className="flex h-screen items-center justify-center">
        <div className="animate-pulse text-aqua-primary">
          <svg className="h-10 w-10" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M12 2v20M17 5H7a5 5 0 0 0 0 10h10" />
          </svg>
        </div>
      </div>
    );
  }
  
  return (
    <I18nContext.Provider value={{ language, setLanguage, t, isRTL }}>
      {children}
    </I18nContext.Provider>
  );
}

export function useI18n() {
  const context = useContext(I18nContext);
  if (!context) {
    throw new Error('useI18n must be used within an I18nProvider');
  }
  return context;
}

// Helper for components that need to access translations outside React context
export function getTranslation(lang: Language, key: string): string {
  const translations = translationsCache[lang] || translationsCache.en;
  return getNestedValue(translations, key) || key;
}

export const supportedLanguages: { code: Language; name: string; nativeName: string }[] = [
  { code: 'en', name: 'English', nativeName: 'English' },
  { code: 'fa', name: 'Persian', nativeName: 'فارسی' },
  { code: 'zh', name: 'Chinese', nativeName: '中文' }
];