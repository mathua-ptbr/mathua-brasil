# Mecanismos diretos e o princípio da revelação

O princípio da revelação afirma que qualquer resultado de equilíbrio de qualquer mecanismo pode ser replicado por um mecanismo direto no qual os agentes relatam seus tipos com veracidade e são induzidos a fazê-lo pela compatibilidade de incentivos. Ele simplifica o desenho de mecanismos porque o planejador pode restringir a atenção a mecanismos diretos e compatíveis com incentivos, em vez de considerar todos os jogos indiretos possíveis. O princípio trata dos resultados de equilíbrio, não de cada detalhe do procedimento original.

## Mecanismos diretos e perfis de tipos

Um mecanismo direto pede a cada um dos $n$ agentes que relate um tipo de um conjunto finito de tipos de tamanho $T$. Com $n$ agentes, o número de perfis de tipos possíveis é
$$T^n.$$
Por exemplo, com $n=3$ agentes e $T=4$ tipos cada, há $4^3=64$ perfis de tipos. O mecanismo atribui um resultado e pagamentos a cada perfil relatado. Como o princípio da revelação se concentra no relato verídico, o planejador pode tratar o perfil de relatos como o perfil de tipos ao analisar os resultados.

## Restrições de compatibilidade de incentivos

Para que um mecanismo direto induza o relato verídico, cada agente de cada tipo deve preferir relatar com veracidade a qualquer relato falso possível. Se um agente tem $T$ tipos possíveis, cada tipo tem $T-1$ relatos falsos alternativos, o que dá $T(T-1)$ comparações por agente. Com $n$ agentes, o número total dessas restrições de incentivo é
$$nT(T-1).$$
Por exemplo, com $n=4$ agentes e $T=5$ tipos, a contagem é $4\cdot5\cdot4=80$. Cada restrição compara a utilidade do relato verídico com a utilidade de um relato falso específico, mantendo fixos os relatos dos outros agentes.

## Utilidade esperada sob relato verídico

Uma vez que um mecanismo direto seja compatível com incentivos, os agentes relatam com veracidade e o planejador pode avaliar o bem-estar sob a distribuição verdadeira de tipos. Se um agente recebe utilidade $u_1$ no estado 1 e $u_2$ no estado 2, com o estado 1 ocorrendo com probabilidade $p$ por cento, a utilidade esperada é
$$\frac{p}{100}u_1+\left(1-\frac{p}{100}\right)u_2.$$
Por exemplo, com $p=40$, $u_1=120$ e $u_2=70$, a utilidade esperada é $0,4(120)+0,6(70)=90$. Esses pagamentos esperados podem ser comparados com os de qualquer mecanismo indireto para verificar a equivalência.

## Definição

Um mecanismo direto para $n$ agentes com conjuntos de tipos $\Theta_i$ consiste em um espaço de relatos $\prod_i\Theta_i$ e uma função de resultado $y\colon\prod_i\Theta_i\to Y$, juntamente com funções de transferência $t_i\colon\prod_i\Theta_i\to\mathbb{R}$. O mecanismo é bayesiano compatível com incentivos se, para todo agente $i$ e tipos $\theta_i,\theta_i'$,
$$E_{\theta_{-i}\mid\theta_i}\bigl[u_i(y(\theta_i,\theta_{-i}),t_i(\theta_i,\theta_{-i}),\theta_i)\bigr]\ge E_{\theta_{-i}\mid\theta_i}\bigl[u_i(y(\theta_i',\theta_{-i}),t_i(\theta_i',\theta_{-i}),\theta_i)\bigr].$$
O princípio da revelação afirma que, para qualquer mecanismo e qualquer equilíbrio dele, existe um mecanismo direto compatível com incentivos que induz o mesmo resultado de equilíbrio.

## Dedução

Dado um mecanismo indireto $M$ e um perfil de estratégias de equilíbrio $s_i(\theta_i)$ de relatos ou ações, defina um mecanismo direto no qual o agente $i$ relata $\theta_i$ e o resultado é $y(\theta)=M(s_1(\theta_1),\dots,s_n(\theta_n))$. Se relatar o tipo verdadeiro não fosse ótimo para algum tipo no novo mecanismo direto, o agente poderia, em vez disso, relatar o tipo cuja aplicação de equilíbrio produziria um desvio melhor em $M$, contradizendo o fato de que $s$ é um equilíbrio de $M$. Portanto, o mecanismo direto é compatível com incentivos e produz o mesmo resultado em cada perfil de tipos. A contagem de restrições decorre do fato de que cada um dos $T$ tipos deve ser comparado com cada um dos $T-1$ relatos falsos para cada um dos $n$ agentes.

## Exemplo resolvido

Um vendedor realiza um leilão indireto no qual os licitantes enviam lances e o maior licitante vence e paga um preço determinado pela regra. Suponha que dar lances com veracidade seja um equilíbrio. O princípio da revelação constrói um mecanismo direto no qual cada licitante simplesmente relata seu valor, e a alocação e o pagamento são iguais aos do leilão no perfil de lances de equilíbrio. Com $n=3$ licitantes e $T=4$ tipos possíveis, há $4^3=64$ perfis de tipos e $3\cdot4\cdot3=36$ restrições de incentivo. Se o relato verídico produz 120 no estado alto (probabilidade de 40 por cento) e 70 no estado baixo, a utilidade esperada é $0,4(120)+0,6(70)=90$.

## Contraexemplo

O princípio da revelação não afirma que todo mecanismo indireto seja ele próprio verídico nem que o mecanismo direto preserve o comportamento fora do equilíbrio. Por exemplo, um leilão inglês tem um equilíbrio em lances fracamente dominantes, e o princípio da revelação garante apenas um mecanismo direto que replica o resultado de equilíbrio, não que o comportamento de lances no leilão original seja igual a relatos verídicos de tipos. Além disso, o princípio se aplica a resultados de equilíbrio; um perfil de estratégias fora do equilíbrio de um mecanismo indireto não precisa corresponder a um mecanismo direto compatível com incentivos.

### Erro comum

Os estudantes às vezes pensam que o princípio da revelação diz que todos os mecanismos são diretos ou que os agentes são forçados a dizer a verdade. Ele diz que o planejador pode encontrar um mecanismo direto equivalente no qual a veracidade é compatível com incentivos, o que é uma restrição sobre os resultados, e não sobre a descrição do procedimento original.

## Conceitos relacionados

Esta aula se baseia em Equilíbrio de Nash bayesiano e Estratégia à prova de manipulação e Gibbard-Satterthwaite. Ela fornece a base para Leilão de Vickrey de segundo preço e leilões ingleses ascendentes.
