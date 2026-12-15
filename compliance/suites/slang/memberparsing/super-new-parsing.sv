
class A;
    function new;
        super.new();
    endfunction

    int i = super.new();
endclass

class B extends A;
    function new;
        int i = 4;
        this.super.new();
        super.new();
    endfunction
endclass
