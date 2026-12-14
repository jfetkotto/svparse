
typedef int aa_t[string];
class C;
    rand int aa[int];
    rand aa_t ab;
    rand int da[];
    rand int q[$];
    rand int x;
    constraint c1 { solve aa.size before x; }
    constraint c2 { disable soft ab.size; }
    constraint c3 { solve da.size, q.size before x; disable soft da.size; disable soft q.size; }
endclass
