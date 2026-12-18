// lrm: 19.3 19.5
// expect: pass
module m (input logic clk, input logic [3:0] a, b, input logic en);
  covergroup cg1 @(posedge clk);
    coverpoint a;
    coverpoint b iff (en);
    cp3: coverpoint a + b;
  endgroup
  covergroup cg2;
    option.per_instance = 1;
    option.name = "x";
    type_option.merge_instances = 1;
    coverpoint a { option.at_least = 2; }
  endgroup : cg2
  covergroup cg3 (int lo, ref logic [3:0] v) with function sample (logic [3:0] x);
    coverpoint x;
    coverpoint v;
  endgroup
  cg1 c1 = new;
  cg2 c2 = new;
  logic [3:0] av;
  cg3 c3 = new(1, av);
  initial begin c2.sample(); c3.sample(a); end
endmodule
