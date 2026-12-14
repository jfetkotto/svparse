
`define TEST(VAL) `"asdf\\\
VAL`"
`TEST(FOO)

`define TEST2(VAL) \asdf\\\
    ,VAL
`TEST2(FOO)
