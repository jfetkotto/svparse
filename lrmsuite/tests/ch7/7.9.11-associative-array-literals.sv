// lrm: 7.9.11
// expect: pass
module m;
  int a [string] = '{"a": 1, "b": 2};
  int b [int] = '{1: 10, 2: 20, default: 0};
  int c [string] = '{default: -1};
  initial begin
    a = '{"x": 1};
    b = '{default: 5};
  end
endmodule
