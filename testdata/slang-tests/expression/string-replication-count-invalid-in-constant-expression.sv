
module m;
    function automatic string f(int n);
        return {n{"x"}};
    endfunction
    localparam string s = f(-1);
endmodule
