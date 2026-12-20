import React, {useState} from 'react';

import EmptyState from 'components/emptyState';
import PatConnectModal from 'containers/modals/PatConnectModal';

import Utils from 'utils';

const AccountNotLinked = () => {
    const [showPatModal, setShowPatModal] = useState(false);

    // Opens OAuth connect link
    const handleConnectAccount = () => {
        window.open(`${Utils.getBaseUrls().pluginApiBaseUrl}/oauth/connect`, '_blank');
    };

    // Opens PAT connect modal
    const handleConnectWithPAT = () => {
        setShowPatModal(true);
    };

    const handlePatModalHide = () => {
        setShowPatModal(false);
    };

    const handlePatActionDone = () => {
        setShowPatModal(false);
        window.location.reload();
    };

    return (
        <>
            <EmptyState
                title='No account connected'
                subTitle={{text: 'Connect your account by clicking the button below'}}
                buttonText='Connect your account'
                buttonAction={handleConnectAccount}
                icon='azure'
                wrapperExtraClass='margin-top-80'
            />
            <div style={{marginTop: 20, textAlign: 'center'}}
            >
                <button
                    onClick={handleConnectWithPAT}
                    className='btn btn-primary'
                    style={{marginRight: 10}}
                >
                    Connect with PAT
                </button>
                <span style={{fontSize: 12, color: '#666'}}
                >or use a personal access token</span>
            </div>
            <PatConnectModal
                isVisible={showPatModal}
                onHide={handlePatModalHide}
                onActionDone={handlePatActionDone}
            />
        </>
    );
};

export default AccountNotLinked;
