
module m;
  logic [1:0] a;
  logic [1:0] b;
  logic [1:0] c;

  initial begin
    deassign a;
    assign b = 2;
    force c = 3;
    release c;
  end

  assign a[0] = 1;
  always_comb a[1] = 1;
  always_comb b = 2;
  always_comb c = 3;

  event e;
  always_comb -> e;
  always_comb ->> e;
endmodule
