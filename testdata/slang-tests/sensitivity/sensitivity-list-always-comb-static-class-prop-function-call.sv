
class C;
    static int i = 4;
endclass

function automatic C foo(int q);
    C c = new;
    return c;
endfunction

module m;
    int j;
    always_comb foo(j).i = 1;
endmodule
