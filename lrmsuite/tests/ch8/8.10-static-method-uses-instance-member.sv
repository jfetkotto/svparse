// lrm: 8.10
// expect: error
// kind: semantic
module m;
  class C;
    int inst;
    static function int f(); return inst; endfunction
  endclass
endmodule
