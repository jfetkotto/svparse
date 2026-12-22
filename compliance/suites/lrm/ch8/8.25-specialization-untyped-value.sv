// lrm: 8.25 6.20.2
// expect: error
// kind: semantic
// error-line: 14
// A parameter with no type takes the type of the value it is given (6.20.2),
// so 5 and 3'd5 have value types that do not match and the specializations
// are two types (8.25 b).
module m;
  class U #(parameter N = 1); int v = N; endclass
  U #(5) u5;
  U #(3'd5) u35;
  initial begin
    u35 = new;
    u5 = u35;
  end
endmodule
