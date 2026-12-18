
class A;
    rand int x;
    static int s;
    function int lim(); return 3; endfunction
endclass

class C;
    A arr[2];
    function void f();
        int rc;
        rc = arr[0].randomize() with { x < lim(); this.x > 0; s == 1; };
        rc = arr[1].randomize() with { this.nope == 1; };
    endfunction
endclass
