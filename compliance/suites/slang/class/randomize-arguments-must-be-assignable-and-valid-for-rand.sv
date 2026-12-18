
class A;
    const int k = 1;
    string str;
    event ev;
    A o;
endclass

class B;
    function void f(A a);
        void'(a.randomize(k));
        void'(a.randomize(str));
        void'(a.randomize(ev));
        void'(a.randomize(o));
    endfunction
endclass
