
class Item;
    rand int v;
endclass

class A;
    typedef struct { rand int a; } s_t;
    typedef struct packed { bit [3:0] a; } p_t;
    typedef enum { X, Y } e_t;
    rand int lo;
    rand int arr[2];
    rand int q[$];
    rand s_t s;
    rand p_t p;
    rand e_t e;
    rand Item h;
    constraint C1 { solve lo before arr, q, s, h; }
    constraint C2 { solve lo before arr[0], arr[1], q.size(), s.a, h.v, p, e; }
endclass
