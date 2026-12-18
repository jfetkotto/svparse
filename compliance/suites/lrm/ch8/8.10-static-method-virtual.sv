// lrm: 8.10 8.20
// expect: error
// kind: semantic
// error-line: 6
module m;
  class C; virtual static function void f(); endfunction endclass
endmodule
