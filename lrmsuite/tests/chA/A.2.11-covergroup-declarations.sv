// lrm: A.2.11
// expect: pass
module m (input logic clk, input logic [3:0] a, b);
  covergroup cg1 @(posedge clk);
    option.per_instance = 1;
    type_option.weight = 1;
    cp: coverpoint a iff (b != 0) {
      bins x = {1};
      bins y[] = {[2:3]};
      bins z = (1 => 2);
      wildcard bins w = {4'b1???};
      ignore_bins ig = {0};
      illegal_bins il = {15};
      bins other = default;
      option.at_least = 2;
    }
    cb: coverpoint b;
    cx: cross cp, cb { bins sel = binsof(cp.x); ignore_bins i2 = binsof(cb); }
  endgroup
  covergroup cg2 (int n) with function sample (int x);
    coverpoint x;
  endgroup
  cg1 c1 = new;
  cg2 c2 = new(1);
endmodule
