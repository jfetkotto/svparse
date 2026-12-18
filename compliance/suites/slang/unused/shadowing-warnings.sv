
class C;
endclass

typedef int Foo;

module m;
    int x;
    initial begin
        int x;  // shadows outer x
        x = 1;
    end

    initial begin
        int C;
    end

    function void Foo(real x);
    endfunction

    int m;
endmodule
