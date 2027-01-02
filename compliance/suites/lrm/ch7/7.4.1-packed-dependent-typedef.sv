// lrm: 7.4.1 8.23
// expect: error
// kind: semantic
// error-line: 8
class A; typedef real word; endclass
class B extends A; endclass
class C #(type P=B);
  typedef P::word [1:0] V;
endclass
module top; C#()::V x; endmodule
