# Teste de Bertrand

O teste de Bertrand refina o teste de Raabe na fronteira em que o limite de Raabe é igual a 1. Ele mede a próxima correção logarítmica à razão entre termos consecutivos.

## O limite de Bertrand

Para uma série de termos positivos, defina
\[
L=\lim_{n\to\infty}\ln n\left[n\left(1-\frac{a_{n+1}}{a_n}\right)-1\right].
\]
Se \(L>1\), a série converge. Se \(L<1\), ela diverge. O teste foi concebido para termos que decrescem como \(1/n\) a menos de um fator de variação lenta, que é exatamente onde o teste de Raabe nada diz.

O fator logarítmico transforma uma correção de tamanho \(1/\ln n\) em um número finito. Sem esse fator, a correção se anularia no limite e não carregaria informação alguma.

## Correções logarítmicas

Tome \(a_n=1/(n(\ln n)^p)\) com \(n\ge2\). Expandindo a razão, obtém-se
\[
\frac{a_{n+1}}{a_n}=1-\frac1n+\frac{p}{n\ln n}+O\left(\frac{1}{n^2}\right).
\]
Depois de multiplicar por \(n\) e subtrair 1, o termo restante é \(p/\ln n\). A multiplicação por \(\ln n\) deixa \(p\), logo \(L=p\).

Isso concorda com a regra conhecida para a p-série logarítmica. O teste converge para \(p>1\) e diverge para \(p\le1\).

## Um fator constante

Um multiplicador constante no termo se cancela na razão. Se \(a_n=c/(n(\ln n)^p)\), a mesma expansão fornece \(L=p\). A constante altera o tamanho de cada termo e o valor da série, mas não pode alterar a convergência.

Quando o logaritmo aparece no numerador, em vez disso, o sinal se inverte. Para \(a_n=(\ln n)^p/n\), o limite é \(-p\), que é menor que 1 para todo \(p\) positivo e relata corretamente a divergência.
