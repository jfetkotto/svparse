// lrm: 6.23 11.3
// expect: error
// kind: semantic
// error-line: 10
module top;
  function automatic int f();
    int arr[2];
    case (type(int))
      type(int): return 7;
      type(arr + 1): return 8;
      default: return 9;
    endcase
  endfunction
  localparam int X = f();
endmodule
