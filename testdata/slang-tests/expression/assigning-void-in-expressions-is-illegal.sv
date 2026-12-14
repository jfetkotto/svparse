
function void foo;
endfunction

module m;
     union tagged {
        void a;
        type(a) b;
    } u;

    var type(foo) a;
    var type(u.a) b;

    initial begin
        a = foo();
        u.a = foo();
    end
endmodule
