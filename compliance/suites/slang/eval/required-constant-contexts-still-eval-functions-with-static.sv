
module m;
  function automatic int f();
    static int j = 5;
    j++;
    return j;
  endfunction

  localparam int p = f();
  logic [f():0] dim;
  logic [7:0] rep = {f(){1'b1}};

  if (f() == 1) begin : g1 end
  case (f()) 1: begin : g2 end endcase
  for (genvar i = 0; i < f(); i++) begin : g3 end

  $info("%0d", f());
endmodule
