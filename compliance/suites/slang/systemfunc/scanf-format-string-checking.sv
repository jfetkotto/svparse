
typedef struct { int a; } us_t;
class C #(type T = int);
    T t;
    function void f(string s);
        void'($sscanf(s, "%s", t));
    endfunction
endclass

module m;
    string s, fmt;
    int i, j, fd;
    logic [7:0] b;
    real r;
    byte ba[4];
    us_t us;
    C #(real) c;
    initial begin
        // Valid uses.
        i = $sscanf(s, "%d %h %x %o %b %c", i, b, i, b, i, b);
        i = $sscanf(s, "%D %H %X %O %B %C %S", i, b, i, b, i, b, s);
        i = $sscanf(s, "%e %f %g %t", r, r, r, r);
        i = $sscanf(s, "%d %f", r, i);
        i = $sscanf(s, "%s %s %s %m", s, b, ba, s);
        i = $sscanf(s, "%u %z %v", i, b, b);
        i = $sscanf(s, "%*d %5d %*10s %3s abc%%", i, s);
        i = $fscanf(fd, "%d:%d", i, j);
        i = $sscanf(s, fmt, i, j, r);
        i = $sscanf(s, "no conversions");

        // Invalid uses.
        i = $sscanf(s, "%d %d", i);
        i = $sscanf(s, "%d", i, j);
        i = $sscanf(s, "%q", i);
        i = $sscanf(s, "%5.2f", r);
        i = $sscanf(s, "%d", us);
        i = $sscanf(s, "%s", r);
        i = $sscanf(s, "%u", r);
        i = $fscanf(fd, "%f", s);
        i = $sscanf(s, "abc %");
        i = $sscanf(s, "%d", );
    end
endmodule
