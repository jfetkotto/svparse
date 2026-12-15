// lrm: 4.9.3
// expect: pass
// A blocking assignment completes before the next statement of its process.
module m;
  function automatic int seq();
    int a = 1, b;
    a = 2;
    b = a;
    return b;
  endfunction
  if (seq() != 2) $error("blocking assignment did not complete in order");
endmodule
