
class base;
    int base_val;
    function void pre_randomize(); endfunction
endclass

class foo #(type T = enum { A, B }, parameter enum { C, D } p = D, int q = p,
            type U = enum { E = q }) extends base;
    T t;
    U u;
    int r = base_val;
    function void post_randomize(); endfunction
endclass

class bar #(type T = enum { F }, int pre_randomize = F);
endclass

class baz #(localparam type T = enum { G }, type U = enum { H }) extends base;
    T t = G;
    U u = H;
endclass

class qux #(int n = 2, type T = enum { I[n] });
endclass

module top;
    foo f1;
    foo #(.T(int)) f2;
    bar b;
    baz c;
    qux d;
    function automatic int get();
        return f1.r + f1.q;
    endfunction
endmodule
