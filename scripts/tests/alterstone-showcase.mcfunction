# Test-only Alterstone comparison display. Only fills air / places into air.
fill 24998 219 24998 25015 219 25018 minecraft:polished_andesite replace air
setblock 25000 220 25000 quinn_alterstone:alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25000 220 25001 quinn_alterstone:alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25001 220 25000 mm:alterstone keep
setblock 25003 220 25000 quinn_alterstone:cobbled_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25003 220 25001 quinn_alterstone:cobbled_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25004 220 25000 mm:cobbled_alterstone keep
setblock 25006 220 25000 quinn_alterstone:mossy_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25006 220 25001 quinn_alterstone:mossy_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25007 220 25000 mm:mossy_alterstone keep
setblock 25009 220 25000 quinn_alterstone:veiny_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25009 220 25001 quinn_alterstone:veiny_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25010 220 25000 mm:veiny_alterstone keep
setblock 25012 220 25000 quinn_alterstone:polished_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25012 220 25001 quinn_alterstone:polished_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25013 220 25000 mm:polished_alterstone keep
setblock 25000 220 25005 quinn_alterstone:chiseled_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25000 220 25006 quinn_alterstone:chiseled_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25001 220 25005 mm:chiseled_alterstone keep
setblock 25003 220 25005 quinn_alterstone:alterstone_bricks_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25003 220 25006 quinn_alterstone:alterstone_bricks_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25004 220 25005 mm:alterstone_bricks keep
setblock 25006 220 25005 quinn_alterstone:polished_veiny_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25006 220 25006 quinn_alterstone:polished_veiny_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25007 220 25005 mm:polished_veiny_alterstone keep
setblock 25009 220 25005 quinn_alterstone:chiseled_veiny_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25009 220 25006 quinn_alterstone:chiseled_veiny_alterstone_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25010 220 25005 mm:chiseled_veiny_alterstone keep
setblock 25012 220 25005 quinn_alterstone:veiny_alterstone_bricks_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="bottom"] keep
setblock 25012 220 25006 quinn_alterstone:veiny_alterstone_bricks_stairs ["minecraft:cardinal_direction"="north","minecraft:vertical_half"="top"] keep
setblock 25013 220 25005 mm:veiny_alterstone_bricks keep
give @s quinn_alterstone:alterstone_stairs 16
tp @s 25006 223 25014 180 25
tellraw @s {"rawtext":[{"text":"Alterstone display: two rows of five variants. Each has normal stairs, upside-down stairs and its source block."}]}
