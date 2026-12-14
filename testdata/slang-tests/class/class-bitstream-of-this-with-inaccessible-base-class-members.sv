
class B;
    local int a;
endclass

class D extends B;
    int b;

    function void foo(D other);
        longint i = longint'(this);
        longint j = {>>{this}};
        int k = $countones(this);
        longint l = longint'(other);
    endfunction
endclass
