import React, { PureComponent } from 'react';
import appEvents from 'app/core/app_events';
import AppNotificationItem from './AppNotificationItem';
import { notifyApp, clearAppNotification } from 'app/core/actions';
import { connectWithStore } from 'app/core/utils/connectWithReduxStore';
import { AppNotification, StoreState } from 'app/types';
import { getGrafanaLiveSrv } from '@grafana/runtime';
import { config } from '@grafana/runtime';

import {
  createErrorNotification,
  createSuccessNotification,
  createWarningNotification,
} from '../../copy/appNotification';
import { AppEvents } from '@grafana/data';

export interface Props {
  appNotifications: AppNotification[];
  notifyApp: typeof notifyApp;
  clearAppNotification: typeof clearAppNotification;
}

// Global WebSocket connection shared across all tabs
let globalLiveSubscription: any = null;
let globalConnectionCount = 0;

// Global sound queue to prevent overlapping sounds
let globalSoundQueue: Array<{ title: string; message: string }> = [];
let globalIsPlayingSound = false;

export class AppNotificationList extends PureComponent<Props> {
  private _isEnabled = true;
  private _listenersAdded = false;
  private _isActiveTab = false;

  async componentDidMount() {
    const { notifyApp } = this.props;

    await this.initializeSoundNotifications();
    this.checkIfActiveTab();

    // Only add listeners once to prevent duplicates
    if (!this._listenersAdded) {
      appEvents.on(AppEvents.alertWarning, payload => notifyApp(createWarningNotification(...payload)));
      appEvents.on(AppEvents.alertSuccess, payload => {
        notifyApp(createSuccessNotification(...payload));
      });
      appEvents.on(AppEvents.alertError, payload => notifyApp(createErrorNotification(...payload)));
      this._listenersAdded = true;
    }

    // Use shared WebSocket connection
    this.subscribeToSoundNotifications();
  }

  componentWillUnmount() {
    // Decrement global connection count
    globalConnectionCount--;

    // If this was the last tab, close the global connection
    if (globalConnectionCount <= 0 && globalLiveSubscription) {
      globalLiveSubscription.unsubscribe();
      globalLiveSubscription = null;
      globalConnectionCount = 0;
    }
  }

  private initializeSoundNotifications() {
    // Check both sound_alert config and live feature toggle
    this._isEnabled = config.soundAlert && config.featureToggles.live;
  }

  private checkIfActiveTab() {
    this._isActiveTab = !document.hidden && document.hasFocus();

    // Listen for tab visibility changes
    const handleVisibilityChange = () => {
      const wasActive = this._isActiveTab;
      this._isActiveTab = !document.hidden && document.hasFocus();

      // If tab just became active and there are queued sounds, start processing
      if (!wasActive && this._isActiveTab && globalSoundQueue.length > 0 && !globalIsPlayingSound) {
        this.processSoundQueue();
      }
    };

    document.addEventListener('visibilitychange', handleVisibilityChange);
    window.addEventListener('focus', handleVisibilityChange);
    window.addEventListener('blur', handleVisibilityChange);
  }

  private subscribeToSoundNotifications() {
    if (!this._isEnabled) {
      return;
    }

    // Only proceed if both sound_alert and live feature are enabled
    if (!config.soundAlert || !config.featureToggles.live) {
      return;
    }

    // Increment global connection count
    globalConnectionCount++;

    // If global connection doesn't exist, create it
    if (!globalLiveSubscription) {
      try {
        const liveSrv = getGrafanaLiveSrv();
        if (liveSrv) {
          globalLiveSubscription = liveSrv.getChannelStream('sound-notifications').subscribe({
            next: (data: any) => {
              // Broadcast to all tabs via localStorage event
              const event = new CustomEvent('soundNotification', {
                detail: { title: data.title, message: data.message },
              });
              window.dispatchEvent(event);
            },
            error: (error: any) => {
              console.error('WebSocket subscription error', error);
            },
          });
        }
      } catch (error) {
        console.error('Failed to subscribe to sound notifications', error);
      }
    }

    // Listen for the custom event
    const handleSoundNotification = (event: CustomEvent) => {
      const { title, message } = event.detail;
      // Show notification in all tabs
      this.props.notifyApp(createSuccessNotification(title, message));
      // Add to sound queue (only if this is the active tab)
      if (this._isActiveTab) {
        this.addToSoundQueue(title, message);
      }
    };

    window.addEventListener('soundNotification', handleSoundNotification as EventListener);
  }

  private addToSoundQueue(title: string, message: string) {
    if (!this._isEnabled) {
      return;
    }

    // Add to global sound queue
    globalSoundQueue.push({ title, message });

    // Start processing queue if not already playing
    if (!globalIsPlayingSound) {
      this.processSoundQueue();
    }
  }

  private async processSoundQueue() {
    if (globalSoundQueue.length === 0) {
      globalIsPlayingSound = false;
      return;
    }

    globalIsPlayingSound = true;

    // Get the first item from queue
    globalSoundQueue.shift();

    // Play the sound
    await this.playSound('alert.wav');

    // Wait a bit before playing the next sound (prevent rapid-fire sounds)
    setTimeout(() => {
      this.processSoundQueue();
    }, 1000); // 1 second delay between sounds
  }

  private async playSound(soundFile: string) {
    if (!this._isEnabled) {
      return;
    }

    // Only play sound if this tab is active/focused
    if (!this._isActiveTab) {
      return;
    }

    try {
      const audio = new Audio(`/public/sounds/${soundFile}`);
      audio.volume = 0.7;

      // Clean up audio object after playback
      audio.addEventListener('ended', () => {
        audio.src = '';
        audio.load();
      });

      await audio.play();
    } catch (error) {
      // Silent fail - audio might be blocked by browser policy
    }
  }

  onClearAppNotification = (id: string) => {
    this.props.clearAppNotification(id);
  };

  render() {
    const { appNotifications } = this.props;

    return (
      <div>
        {appNotifications.map((appNotification, index) => {
          return (
            <AppNotificationItem
              key={`${appNotification.id}-${index}`}
              appNotification={appNotification}
              onClearNotification={id => this.onClearAppNotification(id)}
            />
          );
        })}
      </div>
    );
  }
}

const mapStateToProps = (state: StoreState) => ({
  appNotifications: state.appNotifications.appNotifications,
});

const mapDispatchToProps = {
  notifyApp,
  clearAppNotification,
};

export default connectWithStore(AppNotificationList, mapStateToProps, mapDispatchToProps);
