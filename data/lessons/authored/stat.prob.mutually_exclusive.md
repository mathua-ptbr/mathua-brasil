# Eventos mutuamente exclusivos

Dois eventos são mutuamente exclusivos quando não podem ocorrer ao mesmo tempo. A definição diz respeito à interseção, não às probabilidades dos eventos separados. Uma moeda não pode dar cara e coroa em um único lançamento, então esses dois resultados são mutuamente exclusivos. Uma carta pode ser de copas e uma figura ao mesmo tempo, então esses dois eventos não são.

## Eventos disjuntos

A interseção de eventos mutuamente exclusivos é vazia, o que dá a afirmação de probabilidade

\[
P(A \text{ e } B) = 0.
\]

Essa única equação é o teste. Se a probabilidade conjunta é zero, os eventos são disjuntos. Se é positiva, eles se sobrepõem e não são mutuamente exclusivos, por menor que seja a sobreposição.

A disjunção é uma propriedade dos próprios eventos, enquanto a probabilidade zero é uma consequência. Em um modelo contínuo, um único ponto pode ter probabilidade zero sem ser impossível, então a afirmação de probabilidade é a definição operacional neste curso. A distinção importa na teoria da medida, mas não nos contextos finitos usados aqui.

## A regra da adição

Para eventos mutuamente exclusivos, a regra geral da adição se simplifica para

\[
P(A \text{ ou } B) = P(A) + P(B).
\]

A regra geral subtrai a interseção, e esse termo desaparece quando os eventos são disjuntos. Se uma questão fornece as duas probabilidades marginais e a união, o teste é comparar a união com a soma. Igualdade significa disjunção.

Se a união é menor que a soma, os eventos se sobrepõem. A diferença é exatamente a probabilidade da interseção. É por isso que a regra da adição pode ser rearranjada para recuperar a sobreposição, e por que uma união grande demais sinaliza um erro aritmético em vez de um novo fenômeno.

## Quando a disjunção é possível

Dois eventos com probabilidades \(P(A)\) e \(P(B)\) só podem ser mutuamente exclusivos se

\[
P(A) + P(B) \le 1.
\]

Se a soma ultrapassa um, os eventos devem se sobrepor em algum lugar, porque a probabilidade total não pode ultrapassar um. Se a soma é igual a um, os eventos podem ser disjuntos e, juntos, esgotar o espaço amostral. Se a soma é menor que um, a disjunção é possível e deixa espaço para resultados fora de ambos os eventos.

Essa desigualdade é uma verificação rápida de viabilidade. Ela não prova que dois eventos particulares são disjuntos, porque usa apenas as probabilidades marginais. Ela prova se a disjunção está disponível ou não. Uma resposta positiva significa que o modelo pode colocar os eventos em regiões separadas, enquanto uma resposta negativa descarta esse arranjo.
