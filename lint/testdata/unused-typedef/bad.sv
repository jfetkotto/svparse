module top;
  typedef int local_t;                 // want
  function automatic int f();
    typedef logic [3:0] nib_t;         // want
    return 0;
  endfunction
endmodule
