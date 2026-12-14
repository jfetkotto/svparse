
function void f1(input int a, output int b);
endfunction

function void f2(input int a, b);
endfunction

class C;
    function void foo(output C c); endfunction
    function void bar(C c); endfunction
endclass

module m;
    int i, j;
    C c;
    initial begin
        j = i++ + (i = i - 1);
        j = i++ + (i = 1);
        j[j++] = i; // ok
        j[j++] = j;
        j[(i = 1)] = i;
        j = (j = 1); // ok
        j += (j = 1);

        f1(i, i); // ok
        f1(i++, i);
        f2(i++, (i = 1));

        if ((++i || i == 1) + i) begin end

        c.foo(c);
        c.bar((c = null));
    end
endmodule
