
module my_mod;
  function automatic logic my_func();
    my_func = 1'b1;
    assert (my_func === 1'b1)
      else $error("Expect my_func to return 1 but got %0b", my_func);
  endfunction
endmodule
