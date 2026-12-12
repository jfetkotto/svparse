// lrm: 20.16.1 20.16
// expect: pass
// A PLA task is asynchronous ($async$) or synchronous ($sync$).
module m;
  reg [1:3] mem [1:4];
  reg [1:3] a;
  reg [1:4] b;
  initial begin
    $async$and$array(mem, a, b);
    $sync$and$array(mem, a, b);
  end
endmodule
