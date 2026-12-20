import React, {useState} from 'react';

import Modal from 'components/modal';
import Form from 'components/form';

import pluginConstants from 'pluginConstants';

import usePluginApi from 'hooks/usePluginApi';
import useForm from 'hooks/useForm';

const PatConnectModal = ({isVisible, onHide, onActionDone}: {isVisible: boolean; onHide: () => void; onActionDone: () => void}) => {
    const {formFields, errorState, onChangeFormField, resetFormFields, isErrorInFormValidation} = useForm(
        pluginConstants.form.patConnectModalFields,
    );
    const {makeApiRequestWithCompletionStatus, getApiState} = usePluginApi();

    const [showResultPanel, setShowResultPanel] = useState(false);
    const [errorMessage, setErrorMessage] = useState('');

    const onConfirm = () => {
        if (!isErrorInFormValidation()) {
            makeApiRequestWithCompletionStatus(
                pluginConstants.pluginApiServiceConfigs.connectPat.apiServiceName,
                formFields,
            );
        }
    };

    const {isLoading, isError, error} = getApiState(
        pluginConstants.pluginApiServiceConfigs.connectPat.apiServiceName,
        formFields,
    );

    return (
        <Modal
            show={isVisible}
            title='Connect with Personal Access Token'
            onHide={onHide}
            onConfirm={onConfirm}
            confirmBtnText='Connect'
            cancelDisabled={isLoading}
            confirmDisabled={isLoading}
            loading={isLoading}
            showFooter={!showResultPanel}
            error={errorMessage}
        >
            <>
                {showResultPanel ? (
                    <>
                        <p style={{marginBottom: 20}}>
                            {errorMessage ||
                                (isError ? pluginConstants.messages.error.patConnectFailed : pluginConstants.messages.error.patConnected)}
                        </p>
                        <button
                            onClick={() => {
                                setShowResultPanel(false);
                                setErrorMessage('');
                                onHide();
                                onActionDone();
                            }}
                            className='btn btn-primary'
                        >
                            Close
                        </button>
                    </>
                ) : (
                    <Form
                        key='personalAccessToken'
                        fieldConfig={pluginConstants.form.patConnectModalFields.personalAccessToken}
                        value={formFields.personalAccessToken ?? null}
                        onChange={(newValue) => onChangeFormField('personalAccessToken', newValue)}
                        error={errorState.personalAccessToken}
                        isDisabled={isLoading}
                    />
                )}
            </>
        </Modal>
    );
};

export default PatConnectModal;
