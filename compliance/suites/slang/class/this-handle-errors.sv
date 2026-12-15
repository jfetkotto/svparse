
class C;
    int asdf;
    static function f;
        this.asdf = 1;
    endfunction

    function int g;
        this = new;
    endfunction
endclass

module m;
    initial this.foo = 1;
endmodule
