
class Base;
    function new(int name); endfunction
endclass
class N1 extends Base;
    function new(int name, default); endfunction
endclass

module m;
    N1 n = new(1, 2);
endmodule
