// lrm: 6.23 27.5
// expect: pass
// A type comparison is a constant expression and can select a generate branch.
module m #(parameter type T = int);
  if (type(T) == type(int)) begin : g_int
  end else begin : g_other
    $error("T is int by default");
  end
  if (type(T) != type(int)) begin : g_not_int
    $error("T is int by default");
  end
endmodule
