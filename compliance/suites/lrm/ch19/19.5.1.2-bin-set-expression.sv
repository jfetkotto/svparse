// lrm: 19.5.1.2 19.5
// expect: pass
// A bin may be given a set expression such as an array parameter.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    coverpoint v { bins s[] = {1, 5, LIM}; bins t = v with (item > LIM); }
  endgroup
  cg c = new;
endmodule
