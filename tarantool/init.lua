-- init.lua
-- Tarantool application initialization script
-- Exposes a small in-memory dialog/messages model with simple CRUD helpers.
-- Designed for Tarantool 2.x+

local log = require('log')

-- -- Basic Box configuration
-- box.cfg{
--     listen = os.getenv("TARANTOOL_LISTEN") or 3301,
--     memtx_memory = 128 * 1024 * 1024, -- 128MB
--     pid_file = "tarantool.pid",
-- }

-- One-time schema initialization
box.once("app_init_v1", function()
    log.info("Initializing schema...")
    -- Sequence for dialog ids

    -- Dialogs space: include an auto-increment primary id and a secondary index on user_pair_hash
    box.schema.space.create('dialogs', {
            if_not_exists = true,
            format = {
                {name = 'from_user_id', type = 'string'},
				{name = 'to_user_id', type = 'string'},
                {name = 'message', type = 'string'},
                {name = 'created_at', type = 'datetime'},
				{name = 'user_pair_hash', type = 'unsigned'},
                {name = 'dialog_id', type = 'string'}
            }
        })
    
    -- Primary index (index #0) on id and a non-unique secondary index on user_pair_hash
    box.space.dialogs:create_index('primary', {
			parts = { 'dialog_id' },
			type = 'TREE',
			unique = true
		})
    box.space.dialogs:create_index('secondary', {
            if_not_exists = true,
            parts = {'user_pair_hash'},
			type = 'TREE',
			unique = false
        })
        
    log.info("Schema initialized")
end)
