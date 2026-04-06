import Centrifuge from 'centrifuge/dist/centrifuge.protobuf';
import SockJS from 'sockjs-client';
import { GrafanaLiveSrv, setGrafanaLiveSrv, ChannelHandler, config } from '@grafana/runtime';
import { Observable, Subject, BehaviorSubject } from 'rxjs';

export class GrafanaLiveService implements GrafanaLiveSrv {
  centrifuge: Centrifuge;
  connectionState: BehaviorSubject<boolean>;
  private channels: Map<string, Subject<any>> = new Map();

  constructor() {
    if (!config.featureToggles.live) {
      console.log('Grafana Live disabled - feature toggle not enabled');
      this.connectionState = new BehaviorSubject<boolean>(false);
      return;
    }

    console.log('connecting....');
    // Use the same protocol as the current page (http/https)
    const protocol = location.protocol === 'https:' ? 'https:' : 'http:';
    const liveUrl = `${protocol}//${location.host}${config.appSubUrl}/live/sockjs`;

    this.centrifuge = new Centrifuge(liveUrl, {
      debug: true,
      sockjs: SockJS,
    });

    this.centrifuge.setToken('ABCD');
    this.centrifuge.connect();
    this.connectionState = new BehaviorSubject<boolean>(this.centrifuge.isConnected());

    // Register global listeners
    this.centrifuge.on('connect', this.onConnect);
    this.centrifuge.on('disconnect', this.onDisconnect);
    this.centrifuge.on('publish', this.onPublish);
  }

  onConnect = (ctx: any) => {
    console.log('CONNECT', ctx);
    this.connectionState.next(true);
  };

  onDisconnect = (ctx: any) => {
    console.log('DISCONNECT', ctx);
    this.connectionState.next(false);
  };

  onPublish = (ctx: any) => {
    console.log('onPublish', ctx);
    // Broadcast to all channels
    this.channels.forEach((subject, channelName) => {
      if (ctx.channel === channelName) {
        subject.next(ctx.data);
      }
    });
  };

  getChannelStream<T = any>(channel: string): Observable<T> {
    // Return existing channel if it exists
    if (this.channels.has(channel)) {
      return this.channels.get(channel)!.asObservable();
    }

    // Create new channel
    const subject = new Subject<T>();
    this.channels.set(channel, subject);

    // Subscribe to the channel using a simpler approach
    try {
      // Use the centrifuge subscription method
      this.centrifuge.subscribe(channel, (ctx: any) => {
        subject.next(ctx.data);
      });
    } catch (error) {
      console.error('Failed to create subscription:', error);
    }

    return subject.asObservable();
  }

  initChannel<T>(channel: string, handler: ChannelHandler<T>): void {
    // Store the handler for this channel
    if (!this.channels.has(channel)) {
      this.channels.set(channel, new Subject<T>());
    }
  }

  publish<T>(channel: string, data: any): Promise<T> {
    return new Promise((resolve, reject) => {
      this.centrifuge
        .publish(channel, data)
        .then(result => resolve(result as T))
        .catch(reject);
    });
  }

  getConnectionState(): Observable<boolean> {
    return this.connectionState.asObservable();
  }

  isConnected(): boolean {
    return this.centrifuge.isConnected();
  }

  connect(): void {
    this.centrifuge.connect();
  }

  disconnect(): void {
    this.centrifuge.disconnect();
  }
}

// Create and export the service
const grafanaLiveService = new GrafanaLiveService();
setGrafanaLiveSrv(grafanaLiveService);

// Export the initGrafanaLive function that GrafanaCtrl.ts expects
export const initGrafanaLive = () => {
  // The service is already initialized in the constructor
  return grafanaLiveService;
};

export default grafanaLiveService;
