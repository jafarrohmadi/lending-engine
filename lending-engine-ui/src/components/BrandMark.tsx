import React from 'react';

interface BrandMarkProps {
  className?: string;
}

export const BrandMark: React.FC<BrandMarkProps> = ({ className = 'w-8 h-8' }) => (
  <svg
    viewBox="0 0 36 36"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    className={`${className} shrink-0`}
    aria-hidden="true"
  >
    <rect width="36" height="36" rx="9" fill="#111827" />
    <path
      d="M10.5 11V25H18.5"
      stroke="#FFFFFF"
      strokeWidth="3"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <path
      d="M19 11H25.5M19 18H24.25M19 25H25.5"
      stroke="#3B82F6"
      strokeWidth="2.8"
      strokeLinecap="round"
    />
  </svg>
);
