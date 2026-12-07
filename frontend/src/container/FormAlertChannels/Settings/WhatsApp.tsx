import { Dispatch, SetStateAction } from 'react';
import { useTranslation } from 'react-i18next';
import { Form, Input, Select } from 'antd';
import { FormInstance } from 'antd/lib/form';

import { WhatsAppChannel } from '../../CreateAlertChannels/config';
import { parseRecipients } from '../../CreateAlertChannels/utils';

function WhatsApp({ setSelectedConfig, formInstance }: WhatsAppProps): JSX.Element {
	const { t } = useTranslation('channels');

	const messageType = Form.useWatch('message_type', formInstance) || 'template';

	return (
		<>
			<Form.Item
				name="phone_number_id"
				label={t('field_whatsapp_phone_number_id')}
				required
				tooltip={{
					title: t('tooltip_whatsapp_phone_number_id'),
					overlayInnerStyle: { maxWidth: 400 },
					placement: 'right',
				}}
			>
				<Input
					onChange={(event): void => {
						setSelectedConfig((value) => ({
							...value,
							phone_number_id: event.target.value,
						}));
					}}
					data-testid="whatsapp-phone-number-id-textbox"
				/>
			</Form.Item>

			<Form.Item
				name="access_token"
				label={t('field_whatsapp_access_token')}
				required
				tooltip={{
					title: t('tooltip_whatsapp_access_token'),
					overlayInnerStyle: { maxWidth: 400 },
					placement: 'right',
				}}
			>
				<Input
					onChange={(event): void => {
						setSelectedConfig((value) => ({
							...value,
							access_token: event.target.value,
						}));
					}}
					data-testid="whatsapp-access-token-textbox"
				/>
			</Form.Item>

			<Form.Item
				name="recipients"
				label={t('field_whatsapp_recipients')}
				required
				tooltip={{
					title: t('tooltip_whatsapp_recipients'),
					overlayInnerStyle: { maxWidth: 400 },
					placement: 'right',
				}}
			>
				<Input.TextArea
					rows={2}
					onChange={(event): void => {
						setSelectedConfig((value) => ({
							...value,
							recipients: parseRecipients(event.target.value),
						}));
					}}
					data-testid="whatsapp-recipients-textarea"
					placeholder="+15551234567, +447700900123"
				/>
			</Form.Item>

			<Form.Item name="message_type" label={t('field_whatsapp_message_type')}>
				<Select
					onChange={(value): void => {
						setSelectedConfig((value2) => ({
							...value2,
							message_type: value,
						}));
					}}
					data-testid="whatsapp-message-type-select"
				>
					<Select.Option value="template">
						{t('field_whatsapp_message_type_template')}
					</Select.Option>
					<Select.Option value="text">
						{t('field_whatsapp_message_type_text')}
					</Select.Option>
				</Select>
			</Form.Item>

			{messageType === 'template' ? (
				<>
					<Form.Item
						name="template_name"
						label={t('field_whatsapp_template_name')}
						required
						tooltip={{
							title: t('tooltip_whatsapp_template'),
							overlayInnerStyle: { maxWidth: 400 },
							placement: 'right',
						}}
					>
						<Input
							onChange={(event): void => {
								setSelectedConfig((value) => ({
									...value,
									template_name: event.target.value,
								}));
							}}
							data-testid="whatsapp-template-name-textbox"
						/>
					</Form.Item>

					<Form.Item name="template_language" label={t('field_whatsapp_template_language')}>
						<Input
							onChange={(event): void => {
								setSelectedConfig((value) => ({
									...value,
									template_language: event.target.value,
								}));
							}}
							data-testid="whatsapp-template-language-textbox"
						/>
					</Form.Item>

					<Form.Item
						name="template_body_params"
						label={t('field_whatsapp_template_body_params')}
						tooltip={{
							title: t('tooltip_whatsapp_template_body_params'),
							overlayInnerStyle: { maxWidth: 400 },
							placement: 'right',
						}}
					>
						<Input.TextArea
							rows={3}
							onChange={(event): void => {
								setSelectedConfig((value) => ({
									...value,
									template_body_params: parseRecipients(event.target.value),
								}));
							}}
							data-testid="whatsapp-template-body-params-textarea"
							placeholder="{{ .CommonLabels.alertname }}"
						/>
					</Form.Item>
				</>
			) : (
				<>
					<Form.Item name="text_title" label={t('field_slack_title')}>
						<Input.TextArea
							rows={2}
							onChange={(event): void =>
								setSelectedConfig((value) => ({
									...value,
									text_title: event.target.value,
								}))
							}
							data-testid="whatsapp-text-title-textarea"
						/>
					</Form.Item>

					<Form.Item name="text_body" label={t('field_slack_description')}>
						<Input.TextArea
							rows={4}
							onChange={(event): void =>
								setSelectedConfig((value) => ({
									...value,
									text_body: event.target.value,
								}))
							}
							data-testid="whatsapp-text-body-textarea"
							placeholder={t('placeholder_slack_description')}
						/>
					</Form.Item>
				</>
			)}
		</>
	);
}

interface WhatsAppProps {
	setSelectedConfig: Dispatch<SetStateAction<Partial<WhatsAppChannel>>>;
	formInstance: FormInstance;
}

export default WhatsApp;
