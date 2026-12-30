# Jogos hedônicos e estabilidade de estruturas de coalizão

Modelos de formação de coalizões hedônicas descrevem jogadores que se importam apenas com a composição da própria coalizão. Uma estrutura de coalizão particiona os jogadores em coalizões disjuntas, e noções de estabilidade como equilíbrio de Nash, estabilidade individual e estabilidade do núcleo descrevem quando nenhum jogador ou grupo deseja se reorganizar. Jogos hedônicos são úteis para modelar equipes, alianças e jurisdições.

## Pagamentos de coalizão e valores por membro

Suponha que uma coalizão de tamanho $k$ gere valor total $v(k)=ak+bk^2$ que é dividido igualmente entre seus membros. Cada membro recebe
$$\frac{v(k)}{k}=a+bk.$$
Por exemplo, com $a=12$, $b=3$ e $k=4$, o valor total é $12(4)+3(16)=96$ e cada um dos quatro membros recebe $96/4=24$, que também é igual a $12+3(4)=24$. O pagamento por membro é o objeto que cada jogador compara ao decidir se sai ou entra em uma coalizão.

## Incentivos de desvio individual

Em um jogo hedônico simples de congestionamento, um jogador em uma coalizão de tamanho $k$ recebe pagamento $B-Ck$, em que $B$ é um benefício e $C>0$ é um custo de congestionamento. Se o jogador sai e forma uma coalizão unitária de tamanho 1, o pagamento passa a ser $B-C$. O ganho ao sair é
$$(B-C)-(B-Ck)=C(k-1).$$
Por exemplo, com $B=100$, $C=8$ e $k=6$, o pagamento atual é $100-48=52$, o pagamento unitário é 92, e o ganho ao sair é $8(5)=40>0$. Nessa especificação de custo aditivo, os jogadores sempre preferem coalizões menores, de modo que as coalizões unitárias são estáveis.

## Contagens de estruturas de coalizão

Uma estrutura de coalizão particiona $n$ jogadores em coalizões disjuntas. Se todas as coalizões têm o mesmo tamanho $k$, o número de coalizões na partição é
$$\frac{n}{k}.$$
Por exemplo, particionar 12 jogadores em coalizões de tamanho 3 produz $12/3=4$ coalizões. O número total de partições irrestritas é dado pelos números de Bell, mas estruturas de tamanho igual têm essa contagem imediata de divisibilidade. A estabilidade pode ser avaliada coalizão por coalizão uma vez especificada a estrutura.

## Definição

Um jogo de formação de coalizões hedônicas consiste em um conjunto finito de jogadores $N$ e, para cada jogador $i$, uma relação de preferência sobre as coalizões que contêm $i$. Uma estrutura de coalizão é uma partição $\pi$ de $N$ em coalizões disjuntas não vazias. Uma estrutura de coalizão é Nash estável se nenhum jogador prefere outra coalizão (incluindo a coalizão vazia que representa as unitárias) à sua coalizão atual, e núcleo estável se nenhum grupo de jogadores pode desviar-se de forma lucrativa para formar uma nova coalizão. Em um modelo hedônico com utilidade transferível, cada coalizão $C$ gera valor $v(C)$ dividido entre os membros de acordo com uma regra especificada.

## Dedução

Para divisão igual por membro de $v(k)=ak+bk^2$, o valor total dividido pelo tamanho da coalizão é $(ak+bk^2)/k=a+bk$. Para o pagamento de congestionamento $u_i(k)=B-Ck$, um movimento unilateral para uma coalizão unitária muda o tamanho da coalizão enfrentado pelo jogador que se desvia de $k$ para 1, de modo que a diferença de pagamento é $(B-C)-(B-Ck)=C(k-1)$, positiva sempre que $k>1$ e $C>0$. Uma partição de $n$ jogadores em $q$ coalizões disjuntas, cada uma de tamanho $k$, deve satisfazer $qk=n$, logo $q=n/k$, e tal partição existe apenas quando $k$ divide $n$.

## Exemplo resolvido

Cinco jogadores formam coalizões de acordo com o valor total $v(k)=10k+2k^2$ dividido igualmente. Em uma estrutura com coalizões de tamanhos 3 e 2, os membros da coalizão de tamanho 3 recebem cada um $10+2(3)=16$, enquanto os membros da coalizão de tamanho 2 recebem cada um $10+2(2)=14$. Um membro da coalizão de tamanho 2 gostaria de entrar na coalizão de tamanho 3, se permitido, porque o tamanho da participação aumenta o pagamento em 2 por membro adicionado; se tal fusão é viável depende de a coalizão de tamanho 3 aceitar. Se todos os cinco jogadores formassem uma única coalizão de tamanho 5, cada um receberia $10+2(5)=20$ e nenhum membro melhoraria ao se mover para uma coalizão unitária de pagamento 12.

## Contraexemplo

Uma estrutura pode ser bloqueada por um desvio de grupo mesmo quando nenhum jogador individual quer sair. Suponha que duas coalizões pequenas deem a seus membros pagamento 10, enquanto fundi-las em uma única coalizão daria a cada membro 12. Nenhum jogador pode melhorar unilateralmente se o movimento unilateral for restrito ou se mover-se sozinho produzir apenas 11, mas o par de coalizões pode desviar-se conjuntamente para a coalizão maior e elevar o pagamento de todos os membros. Assim, a estabilidade de Nash não implica estabilidade do núcleo em jogos hedônicos.

### Erro comum

Os estudantes às vezes dividem o valor total de uma coalizão pelo número de coalizões em vez do número de membros, ou comparam o pagamento atual de um jogador com o valor total de outra coalizão em vez de com a parte por membro. Sempre converta o valor da coalizão no pagamento que um membro individual realmente receberia.

## Conceitos relacionados

Esta aula se baseia em Jogos coalizionais com utilidade transferível.
