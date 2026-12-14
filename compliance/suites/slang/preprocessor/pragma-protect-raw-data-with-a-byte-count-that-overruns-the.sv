
module m;
`pragma protect begin_protected
`pragma protect encoding=(enctype="raw", bytes=8), data_block
abc
def
`pragma protect end_protected
logic x;
endmodule
