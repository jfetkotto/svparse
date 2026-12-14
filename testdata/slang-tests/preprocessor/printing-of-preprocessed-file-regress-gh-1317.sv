
`include "inc.v"

`ifdef TEST
    `define TEST2
`endif

module b();

reg [`WIDTH-1:0]t;

endmodule
