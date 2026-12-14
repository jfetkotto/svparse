
class C;
    typedef struct {
        logic a;
        logic b;
        logic c;
    } s_t;

    rand s_t s;

    constraint c {
        s.a dist {
            0 :/ 90,
            1 :/ 10
        };
    }
endclass
