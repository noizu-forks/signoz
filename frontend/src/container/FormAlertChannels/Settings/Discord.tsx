import { Dispatch, SetStateAction } from 'react';
import { useTranslation } from 'react-i18next';
import { Form, Input } from 'antd';

import { DiscordChannel } from '../../CreateAlertChannels/config';
import { isValidDiscordWebhookURL } from '../../CreateAlertChannels/utils';

function Discord({ setSelectedConfig }: DiscordProps): JSX.Element {
	const { t } = useTranslation('channels');

	return (
		<>
			<Form.Item
				name="webhook_url"
				label={t('field_webhook_url')}
				required
				rules={[
					{
						validator: (_, value: string): Promise<void> =>
							!value || isValidDiscordWebhookURL(value)
								? Promise.resolve()
								: Promise.reject(new Error(t('discord_webhook_url_invalid'))),
					},
				]}
				tooltip={{
					title: t('tooltip_discord_url'),
					overlayInnerStyle: { maxWidth: 400 },
					placement: 'right',
				}}
			>
				<Input
					onChange={(event): void => {
						setSelectedConfig((value) => ({
							...value,
							webhook_url: event.target.value,
						}));
					}}
					data-testid="webhook-url-textbox"
				/>
			</Form.Item>

			<Form.Item name="title" label={t('field_slack_title')}>
				<Input.TextArea
					rows={4}
					onChange={(event): void =>
						setSelectedConfig((value) => ({
							...value,
							title: event.target.value,
						}))
					}
					data-testid="title-textarea"
				/>
			</Form.Item>

			<Form.Item name="message" label={t('field_slack_description')}>
				<Input.TextArea
					rows={4}
					onChange={(event): void =>
						setSelectedConfig((value) => ({
							...value,
							message: event.target.value,
						}))
					}
					data-testid="message-textarea"
					placeholder={t('placeholder_slack_description')}
				/>
			</Form.Item>
		</>
	);
}

interface DiscordProps {
	setSelectedConfig: Dispatch<SetStateAction<Partial<DiscordChannel>>>;
}

export default Discord;
