export interface Article {
    id: number;
    title: string;
    preview: string;
    content: string;
    author: string;
    category: string;
    createdAt: string;
    updatedAt: string;
}

export interface Like {
    likes: number;
}

export interface ExchangeRate {
    id: number;
    fromCurrency: string;
    toCurrency: string;
    rate: number;
    date: string;
}

export interface MarketSnapshot {
    id: number;
    name: string;
    category: string;
    value: number;
    changePercent: number;
    unit: string;
    description: string;
    updatedAt: string;
}
