// lrm: 13.4.3 6.23
// expect: error
// kind: semantic
// error-line: 10
module top;
  int state_var;
  function automatic int f();
    case (type(int))
      type(int): return 7;
      type(state_var): return 8;
      default: return 9;
    endcase
  endfunction
  localparam int X = f();
endmodule
