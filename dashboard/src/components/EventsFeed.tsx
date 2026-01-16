"use client";

import { useEffect, useState } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Badge } from "@/components/ui/badge";

export function EventsFeed() {
    const [events, setEvents] = useState<any[]>([]);

    const fetchEvents = async () => {
        try {
            const res = await fetch('/api/events');
            const data = await res.json();
            if (data.events) setEvents(data.events);
        } catch (e) {
            console.error(e);
        }
    };

    useEffect(() => {
        fetchEvents();
        const interval = setInterval(fetchEvents, 5000);
        return () => clearInterval(interval);
    }, []);

    return (
        <Card className="h-full flex flex-col">
            <CardHeader className="pb-2">
                <CardTitle className="text-sm font-medium">Cluster Events</CardTitle>
            </CardHeader>
            <CardContent className="flex-1 min-h-0">
                <ScrollArea className="h-[300px] w-full pr-4">
                    <div className="space-y-4">
                        {events.length === 0 && <div className="text-sm text-muted-foreground text-center pt-8">No events found</div>}
                        {events.map((e) => (
                            <div key={e.id} className="flex flex-col space-y-1 pb-2 border-b last:border-0 border-zinc-100 dark:border-zinc-800">
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-semibold">{e.object}</span>
                                    <span className="text-[10px] text-zinc-500">{new Date(e.time).toLocaleTimeString()}</span>
                                </div>
                                <div className="flex items-start justify-between gap-2">
                                    <p className="text-xs text-zinc-600 dark:text-zinc-400 leading-snug">{e.message}</p>
                                    <Badge variant={e.type === 'Warning' ? 'destructive' : 'outline'} className="text-[10px] h-5 px-1">
                                        {e.reason}
                                    </Badge>
                                </div>
                            </div>
                        ))}
                    </div>
                </ScrollArea>
            </CardContent>
        </Card>
    );
}
