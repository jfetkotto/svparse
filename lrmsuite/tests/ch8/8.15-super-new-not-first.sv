// lrm: 8.15 8.17
// expect: error
// kind: semantic
// error-line: 12
// super.new must be the first statement of the constructor.
module m;
  class A; function new(int v); endfunction endclass
  class B extends A;
    int x;
    function new();
      x = 1;
      super.new(1);
    endfunction
  endclass
endmodule
