CREATE TABLE [dbo].[user_journeys] (
    [id] INT IDENTITY(1,1) PRIMARY KEY,
    [mobile] VARCHAR(15) NOT NULL UNIQUE,
    [pan] VARCHAR(10),
    [dob] DATE,
    [address] VARCHAR(500),
    [state] VARCHAR(20) NOT NULL DEFAULT 'PAN_PENDING',
    [created_at] DATETIME DEFAULT GETDATE(),
    [updated_at] DATETIME DEFAULT GETDATE()
);
