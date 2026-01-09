CREATE PROCEDURE [dbo].[sp_update_address]
    @mobile VARCHAR(15),
    @address VARCHAR(500)
AS
BEGIN
    SET NOCOUNT ON;

    UPDATE [dbo].[user_journeys]
    SET [address] = @address, [state] = 'COMPLETED', [updated_at] = GETDATE()
    OUTPUT INSERTED.[id], INSERTED.[mobile], INSERTED.[pan], INSERTED.[dob], INSERTED.[address], INSERTED.[state], INSERTED.[created_at], INSERTED.[updated_at]
    WHERE [mobile] = @mobile AND [state] = 'ADDRESS_PENDING';
END
