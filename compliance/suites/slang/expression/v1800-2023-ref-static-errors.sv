
function automatic void bar(ref static a);
endfunction

function automatic void foo(ref static a, r);
    bar(a);
endfunction

class C;
    static logic a;
    logic b;
endclass

module m;
    logic r[];
    C c;
    initial begin
        automatic logic a;
        foo(a, r[0]);
        foo(c.a, c.b);
    end
endmodule
