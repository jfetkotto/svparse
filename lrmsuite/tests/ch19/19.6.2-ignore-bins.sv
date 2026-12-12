// lrm: 19.6.2 19.6
// expect: pass
// ignore_bins removes cross products from coverage.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    ca: coverpoint a;
    cb: coverpoint b;
    x: cross ca, cb { ignore_bins zero = binsof(ca) intersect {0}; }
  endgroup
  cg c = new;
endmodule
