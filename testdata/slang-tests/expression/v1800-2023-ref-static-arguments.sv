
function automatic foo(ref static a, r);
    static logic l = r;
endfunction

module m;
    logic a, r;
    logic b = foo(a, r);
endmodule
