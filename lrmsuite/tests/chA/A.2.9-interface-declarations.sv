// lrm: A.2.9
// expect: pass
interface i;
  logic a, b;
  clocking cb @(a); input a; endclocking
  modport m1 (input a);
  modport m2 (input a, output b), m3 (output a);
  modport m4 (import t, import f, export t2);
  modport m5 (input .x(a), output .y(b));
  modport m6 (clocking cb);
  task t; endtask function void f; endfunction task t2; endtask
endinterface
