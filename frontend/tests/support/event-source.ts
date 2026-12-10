import { vi } from "vitest";

export class TestEventSource extends EventTarget {
  static instances: TestEventSource[] = [];

  readonly url: string;
  readonly withCredentials: boolean;
  closed = false;
  onopen: ((event: Event) => void) | null = null;
  onerror: ((event: Event) => void) | null = null;

  constructor(url: string | URL, options?: EventSourceInit) {
    super();
    this.url = String(url);
    this.withCredentials = options?.withCredentials ?? false;
    TestEventSource.instances.push(this);
  }

  close() {
    this.closed = true;
  }

  emit(type: string, payload: unknown) {
    this.dispatchEvent(new MessageEvent(type, { data: JSON.stringify(payload) }));
  }
}

export function installEventSourceMock() {
  TestEventSource.instances = [];
  vi.stubGlobal("EventSource", TestEventSource);
}
