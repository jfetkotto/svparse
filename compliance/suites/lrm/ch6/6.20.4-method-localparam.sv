// lrm: 6.20.4 11.2.1
// expect: error
// kind: semantic
// error-line: 8
module top;
  class C;
    function int f();
      localparam int N = $random();
      return N;
    endfunction
  endclass
  C obj;
  initial begin obj = new(); $display("%d", obj.f()); end
endmodule
