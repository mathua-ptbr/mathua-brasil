# O teste da integral

O teste da integral compara uma série com uma integral imprópria. Ele se aplica a termos positivos que decrescem de forma constante e fornece uma estimativa do erro junto com o veredito.

## Termos decrescentes

Tome \(f\) positiva, contínua e decrescente em \([1,\infty)\), com \(a_n = f(n)\). A soma \(\sum a_n\) e a integral \(\int_1^\infty f\) convergem ou divergem juntas. Para \(f(x) = 1/x^2\) a integral é 1, logo \(\sum 1/n^2\) converge.

## A comparação por integrais

O retângulo sobre \([n, n+1]\) de altura \(f(n)\) cobre o gráfico, e o retângulo de altura \(f(n+1)\) fica sob ele. Somando as desigualdades obtém-se \(\int_1^{N+1} f \le \sum_{n=1}^N f(n) \le f(1) + \int_1^N f\). Para \(f(x) = 1/x\) a integral é \(\log N\), que cresce sem limite, logo a série harmônica diverge.

## Estimativas do resto

A cauda satisfaz \(\int_{N+1}^\infty f \le \sum_{n=N+1}^\infty f(n) \le \int_N^\infty f\). Para \(\sum 1/n^2\) com \(N = 10\) a cauda fica entre \(1/11\) e \(1/10\), aproximadamente. A estimativa é precisa o suficiente para trabalhos numéricos e não exige nenhuma hipótese adicional.

O teste converte uma soma discreta em uma área, e essa mesma área mede o erro de parar cedo.
