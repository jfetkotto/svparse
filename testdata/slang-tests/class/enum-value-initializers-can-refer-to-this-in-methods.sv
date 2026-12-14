
class C;
    int x;
    function void f();
        enum { A = $bits(this.x) } e;
        begin
            enum { B = $bits(this.x) + int'(A) } e2;
        end
    endfunction

    static function void g();
        enum { D = $bits(this.x) } e;
    endfunction
endclass

module m;
    enum { E = $bits(this) } e;
endmodule
