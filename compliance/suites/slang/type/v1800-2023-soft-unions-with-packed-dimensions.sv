
module m;
    union soft { bit [7:0] a; bit [3:0] b; } [1:0] u;
    localparam int w = $bits(u);
endmodule
