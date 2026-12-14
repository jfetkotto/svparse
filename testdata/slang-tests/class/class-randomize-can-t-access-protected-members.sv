
class C;
    protected int a;
    rand bit b;
endclass

class T;
    function f();
        C c = new();
        int i = c.randomize() with {
            if (a == 3) {
                b == 1'b1;
            }
        };
    endfunction
endclass
