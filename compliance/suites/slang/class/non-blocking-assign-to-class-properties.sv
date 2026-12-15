
class C;
    int f;
    function foo; f <= 2; endfunction
endclass

module m;
    initial begin
        automatic C c = new;
        c.f <= 3;
    end
endmodule
