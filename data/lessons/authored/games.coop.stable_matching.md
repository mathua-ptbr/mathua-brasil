# Emparelhamento bilateral e aceitação diferida de Gale-Shapley

Modelos de emparelhamento bilateral alocam parceiros, como estudantes a escolas ou homens a mulheres, com base em preferências de ambos os lados. Um emparelhamento é estável se nenhum par não emparelhado prefere um ao outro em vez dos parceiros que lhe foram atribuídos. O algoritmo de aceitação diferida de Gale-Shapley sempre produz um emparelhamento estável para preferências estritas e é à prova de estratégia para o lado que propõe.

## Contagem de emparelhamentos em mercados um a um

Em um mercado um a um com $n$ homens e $m$ mulheres e $m\ge n$, um emparelhamento que associa cada homem a uma mulher distinta é uma injeção do conjunto dos homens no conjunto das mulheres. O número de tais emparelhamentos é o fatorial decrescente
$$P(m,n)=m(m-1)\cdots(m-n+1)=\frac{m!}{(m-n)!}.$$
Por exemplo, com $n=3$ homens e $m=5$ mulheres, o primeiro homem tem 5 escolhas, o segundo tem 4 e o terceiro tem 3, o que dá $5\cdot4\cdot3=60$ emparelhamentos. Se $m=n$, a contagem se reduz a $n!$ emparelhamentos perfeitos.

## Pares bloqueadores e estabilidade

Dado um emparelhamento que associa todos os $n$ homens a $n$ mulheres, há $n^2$ pares ordenados homem-mulher no total. Exatamente $n$ desses pares são casais emparelhados, então $n^2-n=n(n-1)$ pares não estão emparelhados e são, portanto, candidatos possíveis a bloquear. Um par $(m,w)$ bloqueia o emparelhamento se ambos preferem um ao outro em vez de seus parceiros atuais. Emparelhamentos estáveis são aqueles sem par bloqueador. Por exemplo, com $n=4$, há $16-4=12$ pares homem-mulher não emparelhados que devem falhar em bloquear para que o emparelhamento seja estável.

## Limites de propostas na aceitação diferida

Na aceitação diferida de Gale-Shapley, cada homem propõe às mulheres em ordem de preferência. Uma vez que um homem é rejeitado, ele nunca propõe à mesma mulher novamente, então cada homem pode fazer no máximo $n$ propostas em um mercado $n\times n$. Em todos os $n$ homens, o número total de propostas é, portanto, no máximo
$$n\cdot n=n^2.$$
Por exemplo, com $n=5$ pode haver no máximo 25 propostas em todo o mercado. Essa propriedade de propostas finitas garante a terminação, pois cada rodada ou emparelha permanentemente um novo par ou elimina uma proposta anteriormente não emparelhada.

## Definição

Um mercado de emparelhamento bilateral um a um consiste em dois conjuntos finitos $M$ e $W$ com ordens de preferência estritas sobre o lado oposto para cada participante. Um emparelhamento é uma injeção $\mu\colon M\to W\cup\{\varnothing\}$ tal que cada mulher é emparelhada a no máximo um homem. Um par $(m,w)$ bloqueia $\mu$ se $w$ é aceitável para $m$, $m$ é aceitável para $w$ e cada um prefere o outro à sua atribuição atual. Um emparelhamento é estável se for individualmente racional e não existir par bloqueador. Um emparelhamento é perfeito se $|M|=|W|$ e todo participante estiver emparelhado.

## Dedução

Contagem de injeções: escolha um parceiro distinto para o homem 1 de $m$ maneiras, para o homem 2 de $m-1$ maneiras, e assim por diante até que o homem $n$ tenha $m-n+1$ escolhas restantes. O produto é $m!/(m-n)!$. Para a contagem de pares não emparelhados em um emparelhamento perfeito, o total de $n^2$ pares homem-mulher se divide em $n$ pares emparelhados e $n^2-n$ pares não emparelhados; um par não emparelhado é o único tipo que pode bloquear, pois os pares emparelhados já estão juntos. Para a aceitação diferida, em cada etapa de proposta um homem propõe a uma mulher a quem ainda não se dirigiu; se for rejeitado, ele a remove de sua lista. Como há no máximo $n^2$ propostas distintas e cada etapa ou termina ou remove um par, o algoritmo termina em tempo finito e produz um emparelhamento estável, pois qualquer par bloqueador teria proposto antes da atribuição final.

## Exemplo resolvido

Dois homens $m_1,m_2$ e duas mulheres $w_1,w_2$ têm preferências $m_1:w_1\succ w_2$, $m_2:w_2\succ w_1$, $w_1:m_1\succ m_2$ e $w_2:m_2\succ m_1$. Na aceitação diferida, $m_1$ propõe a $w_1$ e $m_2$ propõe a $w_2$; ambas as mulheres mantêm as propostas. Nenhum homem está livre, então o algoritmo termina com o emparelhamento $(m_1,w_1)$ e $(m_2,w_2)$. Esse emparelhamento é estável: os únicos pares não emparelhados são $(m_1,w_2)$ e $(m_2,w_1)$, e cada homem prefere sua parceira atual, então nenhum par bloqueia. O mercado tem $2!=2$ emparelhamentos perfeitos possíveis e $2^2-2=2$ pares não emparelhados.

## Contraexemplo

A instabilidade pode ocorrer quando as preferências entram em conflito com o emparelhamento realizado. No exemplo dois a dois com preferências $m_1:w_1\succ w_2$, $m_2:w_2\succ w_1$, $w_1:m_1\succ m_2$ e $w_2:m_2\succ m_1$, o emparelhamento $(m_1,w_2)$ e $(m_2,w_1)$ tem par bloqueador $(m_1,w_1)$, pois ambos preferem um ao outro em vez dos parceiros que lhes foram atribuídos. Portanto, esse emparelhamento cruzado não é estável, embora seja um emparelhamento perfeito válido. A aceitação diferida começando pelo lado dos homens proporia às primeiras escolhas e produziria o emparelhamento alinhado estável.

### Erro comum

Os estudantes às vezes testam a estabilidade verificando apenas se um participante emparelhado quer sair, sem verificar se o parceiro desejado também o prefere. Um par bloqueador exige que ambos os lados prefiram um ao outro em vez de seus parceiros atuais.

## Conceitos relacionados

Esta aula se baseia em Imputações e o núcleo de um jogo coalicional e em Emparelhamento estável. Ela fornece a base para Alocação de moradias e ciclos de troca de topo.
