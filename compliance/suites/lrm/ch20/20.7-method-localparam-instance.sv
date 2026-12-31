// lrm: 20.7 6.23 8.19
// expect: error
// kind: semantic
// error-line: 9
module top;
  class C;
    logic [4:0] prop;
    function int f();
      localparam int N = $size(this.prop);
      return N;
    endfunction
  endclass
  C obj;
  initial begin obj = new(); $display("%d", obj.f()); end
endmodule
