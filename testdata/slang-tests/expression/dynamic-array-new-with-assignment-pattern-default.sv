
typedef int DT[];

function DT f1(int i);
    DT d;
    d = new[i] ('{default:3});
    return d;
endfunction

function DT f2();
    return '{default:2, 1:3, 4:5};
endfunction

$static_assert($sformatf("%p", f1(4)) == "'{3, 3, 3, 3}");
$static_assert($sformatf("%p", f2()) == "'{2, 3, 2, 2, 5}");
