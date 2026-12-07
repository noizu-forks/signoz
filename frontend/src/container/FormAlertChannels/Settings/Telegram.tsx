import { Dispatch, SetStateAction } from 'react';
import { useTranslation } from 'react-i18next';
import { Form, Input, InputNumber, Select } from 'antd';

import { TelegramChannel } from '../../CreateAlertChannels/config';

function Telegram({ setSelectedConfig }: TelegramProps): JSX.Element {
	const { t } = useTranslation('channels');

	return (
		<>
			<Form.Item
				name="token"
				label={t('field_telegram_token')}
				required
				tooltip={{
					title: t('tooltip_telegram_token'),
					overlayInnerStyle: { maxWidth: 400 },
					placement: 'right',
				}}
			>
				<Input
					onChange={(event): void => {
						setSelectedConfig((value) => ({
							...value,
							token: event.target.value,
						}));
					}}
					data-testid="telegram-token-textbox"
				/>
			</Form.Item>

			<Form.Item
				name="chat"
				label={t('field_telegram_chat_id')}
				required
				tooltip={{
					title: t('tooltip_telegram_chat_id'),
					overlayInnerStyle: { maxWidth: 400 },
					placement: 'right',
				}}
			>
				<InputNumber
					style={{ width: '100%' }}
					onChange={(value): void => {
						setSelectedConfig((prev) => ({
							...prev,
							chat: typeof value === 'number' ? value : undefined,
						}));
					}}
					data-testid="telegram-chat-id-input"
				/>
			</Form.Item>

			<Form.Item name="parse_mode" label={t('field_telegram_parse_mode')}>
				<Select
					onChange={(value): void => {
						setSelectedConfig((prev) => ({
							...prev,
							parse_mode: value,
						}));
					}}
					data-testid="telegram-parse-mode-select"
				>
					<Select.Option value="HTML">HTML</Select.Option>
					<Select.Option value="Markdown">Markdown</Select.Option>
					<Select.Option value="MarkdownV2">MarkdownV2</Select.Option>
				</Select>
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

interface TelegramProps {
	setSelectedConfig: Dispatch<SetStateAction<Partial<TelegramChannel>>>;
}

export default Telegram;
