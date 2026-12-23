> Conteúdo adaptado de [Algebrica](https://algebrica.org/bayes-theorem/), CC BY-NC 4.0

## O que é e para que serve o Teorema de Bayes

O Teorema de Bayes é um resultado fundamental da teoria das probabilidades que descreve como calcular a probabilidade condicional de uma hipótese dada uma evidência observada. Ele fornece um mecanismo formal para atualizar crenças prévias à luz de novos dados, relacionando a probabilidade a posteriori com a probabilidade a priori e a verossimilhança da evidência observada.


Em termos formais, dados dois eventos \(A\) e \(B\), o Teorema de Bayes afirma que a probabilidade a posteriori do evento \(A\) dado o evento \(B\) é igual à verossimilhança do evento \(B\) dado o evento \(A\) multiplicada pela probabilidade a priori do evento \(A\), tudo dividido pela probabilidade marginal (ou evidência) do evento \(B\).

\[P(A|B) = \frac{P(B|A)P(A)}{P(B)}\]

  * \(P(A|B)\), probabilidade a posteriori: a probabilidade de o evento \(A\) ocorrer dado que o evento \(B\) já ocorreu. Representa nossa crença atualizada sobre \(A\) após observar \(B\).

  * \(P(B|A)\), verossimilhança: a probabilidade de observar o evento $B$ se o evento \(A\) fosse verdadeiro. Mede o quão compatível o dado observado (\(B\)) é com a hipótese (\(A\)).

  * \(P(A)\), probabilidade a priori: a probabilidade inicial de o evento \(A\) ocorrer antes de observar qualquer evidência (\(B\)). Representa nossa crença inicial sobre \(A\).

  * \(P(B)\), probabilidade marginal, ou evidência: a probabilidade global de o evento \(B\) ocorrer. Pode ser calculada como a soma (ou integral, no caso contínuo) das probabilidades de \(B\) condicionadas a todos os estados possíveis de \(A\), ponderadas por suas probabilidades a priori.


Formalmente, a probabilidade marginal de um evento \(B\) é calculada usando a lei da probabilidade total, que expressa \(P(B)\) como a soma das probabilidades de \(B\) condicionadas a todos os eventos possíveis de outro conjunto completo e exclusivo de eventos (como \(A\) e seu complemento \(¬A\)), ponderadas pelas probabilidades desses eventos:

\[P(B) = P(B|A)P(A) + P(B|\neg A)P(\neg A)\]

##### Essa fórmula é crucial porque tem implicações práticas significativas para calcular a probabilidade marginal de um evento (B) ao resolver problemas que utilizam o Teorema de Bayes.

## Como deduzir o Teorema de Bayes

Para deduzir o Teorema de Bayes, consideramos a probabilidade conjunta dos dois eventos \(A\) e \(B\), que pode ser expressa como:

\[(A \cap B) = P(A|B)P(B)\]

Como a interseção de dois conjuntos é comutativa, a ordem não altera o resultado, também temos que a probabilidade conjunta de \(B\) e \(A\) pode ser expressa como:

\[(B \cap A) = P(B|A)P(A)\]

Disso segue que:

\[(A \cap B) = P(A|B)P(B) = P(B|A)P(A) = (B \cap A)\]

Portanto, obtemos:

\[( P(A|B) = \frac{P(B|A)P(A)}{P(B)}\]

## Exemplo

Um sistema de filtragem de e-mails tenta classificar e-mails em duas categorias: spam e não spam. O filtro usa a presença de certas palavras-chave para tomar essa decisão. Vamos considerar a palavra “desconto”.

Primeiro, vamos definir os eventos que ocorrem neste problema:

  * \(S\): o e-mail é spam.
  * \(\neg S\): o e-mail não é spam.
  * \(D\): o e-mail contém a palavra “desconto”.


Agora, vamos considerar as seguintes probabilidades, supondo que a palavra “desconto” está presente em 95% dos e-mails de spam, enquanto está presente em apenas 2% dos e-mails que não são spam.

  * Probabilidade a priori de spam: \(P(S) = 0{,}40\).
  * Probabilidade a priori de não spam: \(P(\neg S) = 0{,}60\).
  * Verossimilhança de “desconto” dado spam: \(P(D|S) = 0{,}95\).
  * Verossimilhança de “desconto” dado não spam: \(P(D|\neg S) = 0{,}02\).


Queremos encontrar a probabilidade de o e-mail ser spam dado que ele contém a palavra “desconto”, que é \(P(S|D)\).


Vamos aplicar o Teorema de Bayes ao nosso problema, e obtemos

\[P(S|D) = \frac{P(D|S)P(S)}{P(D)}\]

Está faltando a probabilidade marginal de encontrar a palavra “desconto” em qualquer e-mail, \(P(D)\). Podemos calculá-la usando a lei da probabilidade total:

\[P(D) = P(D|S)P(S) + P(D|\neg S)P(\neg S)\]

Calculando \(P(D)\), obtemos:

\begin{align*} P(D) &= (0.95 \times 0.40) + (0.02 \times 0.60) \\\\[0.5em] P(D) &= 0.38 + 0.012 \\\\[0.5em] P(D) &= 0.392 \end{align*}

Substituindo o valor \(P(B)\) na fórmula do Teorema de Bayes, obtemos:

\begin{align*} P(S|D) &= \frac{0,95 \times 0,40}{0,392} \\\\[1em] P(S|D) &= \frac{0,38}{0,392} \\\\[1.5em] P(S|D) &\approx 0,969 \end{align*}

Portanto, conclui-se que, dado que o e-mail contém a palavra “desconto”, a probabilidade de ele ser spam é aproximadamente 96,94%.

## Glossário

  * Teorema de Bayes: um resultado fundamental da teoria das probabilidades que descreve como calcular a probabilidade condicional de uma hipótese dada uma evidência observada, fornecendo um arcabouço para atualizar crenças prévias.

  * Probabilidade a posteriori \(P(A|B)\): a probabilidade atualizada de um evento \(A\) ocorrer após observar uma nova evidência \(B\).

  * Probabilidade a priori \(P(A)\): a probabilidade inicial de um evento \(A\) ocorrer antes de observar qualquer evidência.

  * Verossimilhança \(P(B|A)\): a probabilidade de observar a evidência \(B\) se a hipótese \(A\) fosse verdadeira.

  * Probabilidade marginal \(P(B)\): a probabilidade global de a evidência \(B\) ocorrer, independentemente da veracidade da hipótese \(A\). Também chamada de evidência.

  * Probabilidade condicional: a probabilidade de um evento ocorrer dado que outro evento já ocorreu.

  * Probabilidade conjunta \(P(A \cap B)\): a probabilidade de dois eventos \(A\) e \(B\) ocorrerem simultaneamente.
