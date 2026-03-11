const http = require('http');
const { URL } = require('url');

class DeviceControlService {
  constructor() {
    this.state = new Map();
  }

  getState(deviceId) {
    if (!this.state.has(deviceId)) {
      this.state.set(deviceId, {
        deviceId,
        status: 'inactive',
        lastCommand: null,
        updatedAt: new Date().toISOString(),
      });
    }
    return this.state.get(deviceId);
  }

  executeCommand(deviceId, command) {
    const allowed = new Set(['TURN_ON', 'TURN_OFF']);
    if (!allowed.has(command)) {
      throw new Error('Unsupported command');
    }

    const status = command === 'TURN_ON' ? 'active' : 'inactive';
    const next = {
      deviceId,
      status,
      lastCommand: command,
      updatedAt: new Date().toISOString(),
    };
    this.state.set(deviceId, next);
    return next;
  }
}

const service = new DeviceControlService();

function writeJson(res, statusCode, payload) {
  const body = Buffer.from(JSON.stringify(payload));
  res.writeHead(statusCode, {
    'Content-Type': 'application/json',
    'Content-Length': body.length,
  });
  res.end(body);
}

function readJsonBody(req) {
  return new Promise((resolve, reject) => {
    let body = '';
    req.on('data', (chunk) => {
      body += chunk;
      if (body.length > 1_000_000) {
        reject(new Error('Payload too large'));
      }
    });
    req.on('end', () => {
      try {
        resolve(body ? JSON.parse(body) : {});
      } catch (error) {
        reject(new Error('Invalid JSON'));
      }
    });
    req.on('error', reject);
  });
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url, 'http://localhost');
  const path = url.pathname;
  const method = req.method;

  if (method === 'GET' && path === '/health') {
    writeJson(res, 200, { status: 'ok', service: 'device-control-api' });
    return;
  }

  const stateMatch = path.match(/^\/devices\/([^/]+)\/state$/);
  if (method === 'GET' && stateMatch) {
    const deviceId = decodeURIComponent(stateMatch[1]);
    writeJson(res, 200, service.getState(deviceId));
    return;
  }

  const commandMatch = path.match(/^\/devices\/([^/]+)\/commands$/);
  if (method === 'POST' && commandMatch) {
    const deviceId = decodeURIComponent(commandMatch[1]);
    try {
      const body = await readJsonBody(req);
      const command = body.command;
      if (!command) {
        writeJson(res, 400, { error: 'command is required' });
        return;
      }
      const result = service.executeCommand(deviceId, command);
      writeJson(res, 202, result);
    } catch (error) {
      const status = error.message === 'Unsupported command' || error.message === 'Invalid JSON' ? 400 : 500;
      writeJson(res, status, { error: error.message });
    }
    return;
  }

  writeJson(res, 404, { error: 'not found' });
});

const port = Number(process.env.PORT || 8091);
server.listen(port, '0.0.0.0', () => {
  console.log(`device-control-api started on :${port}`);
});
