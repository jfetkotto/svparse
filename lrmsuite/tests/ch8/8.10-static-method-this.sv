// lrm: 8.10 8.11
// expect: error
// kind: semantic
// error-line: 8
module m;
  class C;
    int x;
    static function int f(); return this.x; endfunction
  endclass
endmodule
