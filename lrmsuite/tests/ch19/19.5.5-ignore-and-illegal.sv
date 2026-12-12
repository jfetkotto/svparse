// lrm: 19.5.5 19.5.6
// expect: pass
module m (input logic [3:0] v);
  covergroup cg;
    coverpoint v {
      ignore_bins ig = {0, 15};
      illegal_bins il = {[10:12]};
      ignore_bins igt = (1 => 2);
      illegal_bins ilt = (3 => 4);
      bins ok = {[1:9]};
    }
  endgroup
endmodule
