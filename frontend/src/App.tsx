import React from 'react';
import './App.css';
import Analyzer from './pages/Analyzer';

function App() {
    return (
        <div className="App">
            <header className="App-header">
                <div>
                    <p className="App-kicker">Network intelligence</p>
                    <h1>Network Mapper</h1>
                </div>
                <p>Map infrastructure from L1 to L7.</p>
            </header>
            <main className="App-main">
                <Analyzer />
            </main>
            <footer className="App-footer">
                <p>Apache License 2.0</p>
            </footer>
        </div>
    );
}

export default App;