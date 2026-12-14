
class A;
    rand int x;
    A other;
    A next[4];

    function void f();
        int i;
        i = x++ + x;
        i = x++ + this.x;
        i = this.x++ + x;
        i = x++ + other.x; // ok

        // The handle expression is evaluated only once.
        i = other.next[i++].randomize() with { x < 1; this.x > 0; };
    endfunction
endclass
