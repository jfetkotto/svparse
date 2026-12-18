// lrm: 19.6.3 19.6
// expect: pass
// illegal_bins marks cross products that are errors when they occur.
module m (input logic [7:0] v, input logic [3:0] a, b);
  localparam int LIM = 10;
  covergroup cg;
    ca: coverpoint a;
    cb: coverpoint b;
    x: cross ca, cb { illegal_bins bad = binsof(ca) intersect {15} && binsof(cb) intersect {15}; }
  endgroup
  cg c = new;
endmodule
