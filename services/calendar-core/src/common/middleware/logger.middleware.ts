import { Injectable, NestMiddleware } from '@nestjs/common';
import { Request, Response, NextFunction } from 'express';

@Injectable()
export class LoggerMiddleware implements NestMiddleware {
  use(req: Request, res: Response, next: NextFunction) {
    const { method, ip } = req;
    // Headers carry the API token and bodies carry personal data, so neither is logged. The query
    // string is dropped too: the OAuth callback receives its authorization code there.
    const path = req.originalUrl.split('?')[0];
    const startTime = Date.now();

    console.log(
      `[${new Date().toISOString()}] ${method} ${path} - IP: ${ip}`,
    );

    res.on('finish', () => {
      const { statusCode } = res;
      const duration = Date.now() - startTime;
      console.log(
        `[${new Date().toISOString()}] ${method} ${path} ${statusCode} - ${duration}ms`,
      );
    });

    next();
  }
}
