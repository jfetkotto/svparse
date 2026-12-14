
class base;
    function new(string name);
    endfunction
endclass

class A extends base;
    function new(string name);
        begin
            super.new(name);
        end
    endfunction
endclass

class B extends base;
    function new(string name);
        int i;
        begin : blk
            int j;
            begin
                super.new(name);
                j = 1;
            end
        end
    endfunction
endclass

class C extends base;
    function new(string name);
        blah();
        begin
            super.new(name);
        end
    endfunction

    function void blah();
    endfunction
endclass

class D extends base;
    function new(string name);
        fork
            super.new(name);
        join_none
    endfunction
endclass

module top;
    A a = new("a");
    B b = new("b");
endmodule
