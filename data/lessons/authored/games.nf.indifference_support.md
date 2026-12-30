# Princípio da indiferença e enumeração de suportes

Em um equilíbrio de Nash em estratégias mistas, toda estratégia pura no suporte de um jogador deve produzir o mesmo pagamento esperado contra a mistura do oponente; caso contrário, o jogador deslocaria probabilidade para a ação melhor. Esse princípio da indiferença transforma as condições de equilíbrio em equações lineares. A enumeração de suportes resolve essas equações para cada suporte candidato e mantém as soluções que têm probabilidades não negativas e satisfazem as desigualdades de melhor resposta fora do suporte.

## Princípio da indiferença para jogos dois por dois

Suponha que os pagamentos do jogador coluna sejam $A,B$ contra a linha 1 e $C,D$ contra a linha 2. Se o jogador linha escolhe a linha 1 com probabilidade $p$, o pagamento esperado do jogador coluna pela coluna 1 é $pA+(1-p)C$ e pela coluna 2 é $pB+(1-p)D$. A indiferença exige
$$pA+(1-p)C=pB+(1-p)D,$$
de modo que a probabilidade percentual na linha 1 é
$$100p=\frac{100(D-C)}{(A-C)+(D-B)}.$$
Para $A=140$, $B=80$, $C=100$, $D=140$ isso dá $100p=100(40)/(40+60)=40$ por cento, e o denominador é positivo porque as duas colunas se cruzam.

## Enumeração de suportes para jogos dois por dois

Um par de suportes $(S_1,S_2)$ consiste em um subconjunto não vazio $S_1$ das estratégias do jogador 1 e um subconjunto não vazio $S_2$ das estratégias do jogador 2. Com $m$ e $n$ estratégias puras há $(2^m-1)(2^n-1)$ pares de suportes não vazios a inspecionar. Para $m=n=2$ há $3\cdot3=9$ pares: quatro pares puros, quatro pares misto-puro e um par totalmente misto. Para $m=n=3$ há $7\cdot7=49$ pares, e é por isso que a enumeração de suportes completa só é prática para jogos pequenos.

## Pagamento de indiferença e valor de um jogo dois por dois

Em um jogo de soma zero dois por dois com pagamentos da linha
$$A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$$
e denominador não nulo $a-b-c+d$, o valor do jogo é
$$v=\frac{ad-bc}{a-b-c+d}.$$
A mistura de equilíbrio do jogador linha é $(p,1-p)$ com $p=(d-c)/(a-b-c+d)$, e a do jogador coluna é $(q,1-q)$ com $q=(d-b)/(a-b-c+d)$. Por exemplo, com $A=\begin{pmatrix}4&1\\2&3\end{pmatrix}$ o valor é $(12-2)/(4-1-2+3)=10/4=2.5$, a mistura da linha coloca probabilidade $1/4$ na linha 1, e a mistura da coluna coloca probabilidade $1/2$ na coluna 1. A fórmula falha apenas quando o denominador é zero, que é o caso degenerado em que as linhas ou as colunas não se cruzam.

## Definição

Para um perfil misto $\sigma$, o suporte da estratégia do jogador $i$ é $\operatorname{supp}(\sigma_i)=\{s_i\in S_i:\sigma_i(s_i)>0\}$. O princípio da indiferença afirma que, em um equilíbrio de Nash, todo $s_i\in\operatorname{supp}(\sigma_i)$ maximiza $U_i(s_i,\sigma_{-i})$ sobre todos os $s_i\in S_i$, e toda estratégia pura recebe o mesmo pagamento $U_i(\sigma)$. A enumeração de suportes considera cada par de suportes não vazios, resolve as equações lineares de indiferença nesses suportes e verifica as probabilidades resultantes e as desigualdades fora do suporte.

## Dedução

Fixe um jogo de soma zero dois por dois totalmente misto. Seja o jogador linha misturando $p$ na linha 1 e o jogador coluna misturando $q$ na coluna 1. O pagamento esperado do jogador linha é
$$U(p,q)=pq\,a+p(1-q)b+(1-p)q\,c+(1-p)(1-q)d.$$
Em um equilíbrio interior, cada jogador é indiferente entre as ações puras, de modo que $\partial U/\partial p=0$ e $\partial U/\partial q=0$. Resolver as duas equações lineares dá $p=(d-b)/(a-b-c+d)$ e $q=(d-c)/(a-b-c+d)$ com valor $v=(ad-bc)/(a-b-c+d)$. Para suportes de fronteira, as mesmas equações se aplicam à submatriz restrita e a ação de fora deve ter pagamento esperado fracamente menor.

## Exemplo resolvido

Considere o jogo de soma zero
$$\begin{pmatrix}4&1\\2&3\end{pmatrix}.$$
O denominador é $4-1-2+3=4$, então o valor é $(4\cdot3-1\cdot2)/4=10/4=2.5$. O jogador linha mistura $p=(d-c)/(a-b-c+d)=(3-2)/4=0.25$ na linha 1, e o jogador coluna mistura $q=(d-b)/(a-b-c+d)=(3-1)/4=0.5$ na coluna 1. Contra essa mistura da coluna, a linha 1 paga $0.5(4)+0.5(1)=2.5$ e a linha 2 paga $0.5(2)+0.5(3)=2.5$, então o jogador linha é indiferente. Contra a mistura da linha, a coluna 1 paga $0.25(4)+0.75(2)=2.5$ e a coluna 2 paga $0.25(1)+0.75(3)=2.5$, então o jogador coluna também é indiferente.

## Contraexemplo

Nem toda solução das equações de indiferença é um equilíbrio. Em
$$\begin{pmatrix}5&0\\4&1\end{pmatrix}$$
a linha 1 domina estritamente a linha 2 contra toda coluna, então o jogo não tem equilíbrio totalmente misto: as equações de indiferença para o jogador coluna não conseguem tornar ambas as colunas atrativas nem produzir uma mistura interior válida. A enumeração de suportes rejeita tais candidatos porque ou uma probabilidade sai de $[0,1]$ ou a ação omitida produz um pagamento estritamente maior.

### Erro comum

Um erro frequente é misturar as estratégias de um jogador para tornar esse mesmo jogador indiferente, em vez de tornar o oponente indiferente. As probabilidades de mistura de cada jogador são determinadas pelas diferenças de pagamento do oponente, não pelos pagamentos do próprio jogador em um jogo de soma zero.

## Conceitos relacionados

Esta aula se baseia em Estratégias mistas e pagamentos esperados. Ela fornece a base para o teorema da existência de Nash para jogos finitos.
