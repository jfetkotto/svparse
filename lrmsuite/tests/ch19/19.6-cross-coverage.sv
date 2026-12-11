// lrm: 19.6 19.6.1 19.6.1.1 19.6.1.2 19.6.1.3 19.6.1.4 19.6.2 19.6.3
// expect: pass
module m (input logic [3:0] a, b, input logic en);
  covergroup cg;
    ca: coverpoint a { bins lo = {[0:7]}; bins hi = {[8:15]}; }
    cb: coverpoint b { bins lo = {[0:7]}; bins hi = {[8:15]}; }
    x1: cross ca, cb;
    x2: cross ca, cb iff (en);
    x3: cross ca, cb {
      bins both_lo = binsof(ca.lo) && binsof(cb.lo);
      bins either_hi = binsof(ca.hi) || binsof(cb.hi);
      bins not_lo = !binsof(ca.lo);
      bins sel = binsof(ca) intersect {[0:3]};
      ignore_bins ig = binsof(ca.hi) && binsof(cb.hi);
      illegal_bins il = binsof(ca.lo) with (a > 100);
      bins grp = binsof(ca.lo) && binsof(cb);
    }
    cross a, b;
    cross ca, cb { option.weight = 2; }
  endgroup
endmodule
