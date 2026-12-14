import { SidebarHeader } from '@/components/ui/sidebar';
import { cn } from '@/utils';
import { Link } from '@/utils/router-shim';

interface AppSidebarHeaderProps {
    showContent: boolean;
}

export default function AppSidebarHeader({ showContent }: AppSidebarHeaderProps) {
    return (
        <SidebarHeader className="px-5 pt-5 pb-8">
            <Link to="/school" className={cn('flex items-center', !showContent ? 'justify-center' : 'justify-start')}>
                {showContent ? (
                    <span className="text-xl font-semibold tracking-tight text-gray-800 dark:text-white/90">
                        Aksara
                    </span>
                ) : (
                    <span className="flex size-8 items-center justify-center rounded-lg bg-brand-500 text-sm font-bold text-white">
                        A
                    </span>
                )}
            </Link>
        </SidebarHeader>
    );
}
