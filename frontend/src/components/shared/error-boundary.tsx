import { Component, type PropsWithChildren } from 'react';

export class ErrorBoundary extends Component<
  PropsWithChildren,
  { failed: boolean }
> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  componentDidCatch() {
    // Deliberately exclude exception details and component paths from public output.
  }
  render() {
    if (this.state.failed)
      return (
        <main className="fallback">
          <h1>Something went wrong.</h1>
          <p>Please reload the page and try again.</p>
          <a href="/">Return to ReserveNa</a>
        </main>
      );
    return this.props.children;
  }
}
