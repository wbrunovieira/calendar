import {
  BadRequestException,
  Controller,
  Get,
  Post,
  Delete,
  Param,
  Query,
  Redirect,
  HttpCode,
  HttpStatus,
  Logger,
} from '@nestjs/common';
import { Public } from '../../../../common/auth/public.decorator';
import { createOAuthState, verifyOAuthState } from '../services/oauth-state';
import { GoogleOAuthService } from '../services/google-oauth.service';
import { ConnectGoogleCalendarUseCase } from '../../application/use-cases/connect-google-calendar.use-case';
import { DisconnectGoogleCalendarUseCase } from '../../application/use-cases/disconnect-google-calendar.use-case';
import { PullGoogleChangesUseCase } from '../../application/use-cases/pull-google-changes.use-case';

@Controller('google-calendar')
export class GoogleCalendarController {
  private readonly logger = new Logger(GoogleCalendarController.name);

  constructor(
    private readonly googleOAuthService: GoogleOAuthService,
    private readonly connectGoogleCalendar: ConnectGoogleCalendarUseCase,
    private readonly disconnectGoogleCalendar: DisconnectGoogleCalendarUseCase,
    private readonly pullGoogleChanges: PullGoogleChangesUseCase,
  ) {}

  @Get('auth/connect')
  @Redirect()
  connect(@Query('calendarId') calendarId: string) {
    if (!calendarId) throw new BadRequestException('calendarId is required');
    const state = createOAuthState(calendarId, process.env.GOOGLE_CLIENT_SECRET ?? '');
    const url = this.googleOAuthService.getAuthorizationUrl(state);
    return { url };
  }

  // Google redirects the browser here, so no API token can come along; the signed state stands in.
  @Public()
  @Get('auth/callback')
  @Redirect()
  async callback(
    @Query('code') code: string | undefined,
    @Query('state') state: string,
  ) {
    const calendarId = verifyOAuthState(state, process.env.GOOGLE_CLIENT_SECRET ?? '');
    if (!calendarId) throw new BadRequestException('Invalid or expired OAuth state');

    const frontendUrl = process.env.GOOGLE_FRONTEND_REDIRECT_URI || 'http://localhost:3000/settings/integrations';
    // Google omits the code when the user declines consent.
    if (!code) return { url: `${frontendUrl}?connected=false` };

    try {
      await this.connectGoogleCalendar.execute(code, calendarId);
    } catch (error) {
      // The browser is on the API's domain here, so an exception would leave the user on raw JSON.
      // Message only: a Google client error object carries the request, code included.
      this.logger.error(`Google connection failed: ${error instanceof Error ? error.message : 'unknown error'}`);
      return { url: `${frontendUrl}?connected=error` };
    }
    return { url: `${frontendUrl}?connected=true` };
  }

  @Delete('auth/disconnect/:calendarId')
  @HttpCode(HttpStatus.NO_CONTENT)
  async disconnect(@Param('calendarId') calendarId: string) {
    await this.disconnectGoogleCalendar.execute(calendarId);
  }

  @Post('sync/:calendarId/pull')
  async pullSync(@Param('calendarId') calendarId: string) {
    const result = await this.pullGoogleChanges.execute(calendarId);
    return { data: result };
  }
}
