
module m;
    function int f(int v); return v; endfunction
    int a;
    initial begin
        $display (* foo *) ("x");
        $finish (* foo *);
        a = $bits (* foo *) (a);
        a = f (* foo *) (a);
    end
endmodule
