
module m;
    function f(int i); endfunction
    int i = f(3 iff 4);
    int j = f((((4)[*3])));
endmodule
