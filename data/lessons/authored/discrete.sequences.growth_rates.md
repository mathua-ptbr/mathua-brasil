# Comparando taxas de crescimento

Duas funções podem ambas crescer sem limite e ainda assim estarem muito distantes uma da outra. Compará-las quando \(n \to \infty\) é o que torna significativas as afirmações sobre algoritmos, porque os fatores constantes deixam de importar e o formato do crescimento é que decide.

## Comparando crescimentos

Escrevemos \(f \prec g\) quando \(f(n)/g(n) \to 0\): \(g\) eventualmente supera \(f\) em muito, não importa quão grandes sejam as constantes. Os logaritmos são as mais lentas das funções comuns, depois vêm as potências, depois as exponenciais e depois os fatoriais; dentro de cada família, o expoente é que decide.

A ordem não diz respeito a um \(n\) em particular. \(2^n\) começa abaixo de \(n^3\) e a ultrapassa em \(n = 10\), e é por isso que comparar alguns valores não é uma comparação de crescimento.

## Logaritmos, potências e fatoriais

\(\log n \prec \sqrt{n} \prec n \prec n \log n \prec n^2 \prec n^3 \prec 2^n \prec n!\). Cada passo é uma afirmação sobre uma razão: \(n/\log n \to \infty\), \(n^2/(n \log n) = n/\log n \to \infty\), e \(2^n/n^3 \to \infty\) porque uma exponencial vence qualquer polinômio.

O fatorial é o mais rápido das sequências comuns: \(n! \ge (n/2)^{n/2}\), que já é exponencial em \(n \log n\). É por isso que a enumeração por força bruta sobre permutações só é viável para \(n\) pequeno.

## Limites que decidem

O teste confiável é o limite da razão. Se \(f/g \to 0\), então \(f \prec g\); se tende a uma constante positiva, as duas têm o mesmo crescimento; e se diverge, então a desigualdade corre no sentido oposto. A regra de L'Hôpital e os limites padrão dão conta da maioria dos casos, uma vez que a razão esteja escrita.

Para \(n \log n\) contra \(n^{1{,}5}\), a razão é \(\log n / \sqrt{n}\), que tende a zero, logo \(n \log n\) é a mais lenta. Esse único limite é o motivo pelo qual a ordenação por comparação em \(n \log n\) vence uma ordenação quadrática, e é o tipo de questão que a prova pede.
