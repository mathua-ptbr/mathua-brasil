# Conjuntos típicos e cotas de volume

Os conjuntos típicos transformam a propriedade de equipartição assintótica em desigualdades explícitas de probabilidade e de contagem. Eles são a principal ferramenta para provar a atingibilidade da codificação de fonte e para limitar o número de mensagens distinguíveis na codificação de canal.

## Definição de conjunto típico e cotas de probabilidade

Para $\epsilon>0$ e comprimento de bloco $n$, defina o conjunto típico
$$A_\epsilon^{(n)}=\left\{x^n:\left|-\frac1n\log_2 p(x^n)-H(X)\right|\le\epsilon\right\}.$$
Pertencer a esse conjunto é equivalente à cota de probabilidade bilateral
$$2^{-n(H+\epsilon)}\le p(x^n)\le 2^{-n(H-\epsilon)}.$$
Pela lei fraca dos grandes números, $\Pr(A_\epsilon^{(n)})\to 1$ quando $n\to\infty$ para uma fonte iid. Para $n$ finito, a garantia de probabilidade exige $n$ suficientemente grande para que a média amostral se concentre dentro de $\epsilon$.

## Cotas de tamanho e de volume

Multiplicando a cota inferior de probabilidade pelo número de sequências típicas e somando, obtém-se
$$(1-\epsilon)2^{n(H-\epsilon)}\le |A_\epsilon^{(n)}|\le 2^{n(H+\epsilon)}$$
para $n$ suficientemente grande quando $\Pr(A_\epsilon^{(n)})\ge 1-\epsilon$. A cota superior decorre do fato de que a probabilidade total do conjunto é no máximo um e cada um de seus elementos tem probabilidade de pelo menos $2^{-n(H+\epsilon)}$. A fração de todas as cadeias de comprimento $n$ que é típica decai como $2^{-n(\log_2|\mathcal X|-H)}$ sempre que $H<\log_2|\mathcal X|$.

## Cota de união e aplicações

Os argumentos com conjuntos típicos combinam uma cota de contagem com uma cota de união sobre palavras-código boas. Se cada mensagem é associada a uma sequência típica e há no máximo $2^{n(H+\epsilon)}$ sequências típicas distintas, então no máximo essa quantidade de mensagens pode ser representada com erro zero no expoente de bloco $H$. Na codificação de canal, o mesmo cálculo de volume, aplicado a pares conjuntamente típicos, fornece o lema de empacotamento e a metade de atingibilidade do teorema do canal com ruído de Shannon.

## Dedução

Pertencer a $A_\epsilon^{(n)}$ é equivalente a $|-(1/n)\log_2 p(x^n)-H(X)|\le\epsilon$, o que fornece $2^{-n(H+\epsilon)}\le p(x^n)\le2^{-n(H-\epsilon)}$. Somando a cota inferior sobre o conjunto típico e usando $\Pr(A_\epsilon^{(n)})\ge1-\epsilon$, obtém-se a cota superior $|A_\epsilon^{(n)}|\le2^{n(H+\epsilon)}$. Somando a cota superior e usando $\Pr(A_\epsilon^{(n)})\le1$, obtém-se a cota inferior $|A_\epsilon^{(n)}|\ge(1-\epsilon)2^{n(H-\epsilon)}$. Dividindo por $2^n$, obtém-se a fração típica $2^{-n(\log_2|\mathcal X|-H)}$.

## Exemplo resolvido

Considere uma fonte iid com entropia $H=3/2$ bits, comprimento de bloco $n=4$ e tolerância $\epsilon=1/2$ bit. Toda sequência típica satisfaz então
$$2^{-4(3/2+1/2)}\le p(x^4)\le 2^{-4(3/2-1/2)},$$
isto é, $2^{-8}\le p(x^4)\le 2^{-4}$, ou entre $1/256$ e $1/16$. A cota superior de tamanho é $|A_{1/2}^{(4)}|\le 2^8=256$. Se a probabilidade do conjunto típico é de pelo menos $1-\epsilon=1/2$, a cota inferior de tamanho é $|A_{1/2}^{(4)}|\ge (1/2)2^{4}=8$. Assim, o conjunto típico contém entre 8 e 256 sequências para esses parâmetros.

## Contraexemplo

O conjunto típico pode ser vazio para $n$ pequeno quando $\epsilon=0$ e as probabilidades não são potências exatas de $1/2$. Por exemplo, seja $X$ uniforme sobre três símbolos, de modo que $H=\log_2 3$, e seja $n=1$. Nenhum resultado isolado tem $p(x)=1/3=2^{-H}$, pois $1/3$ não é uma potência de dois, logo $A_0^{(1)}=\varnothing$ mesmo que a fonte tenha entropia positiva. O teorema assintótico exige $n$ grande e, tipicamente, $\epsilon>0$.

### Erro comum

Um erro comum é tratar $|A_\epsilon^{(n)}|=2^{nH}$ como uma identidade exata e esquecer os fatores exponenciais de tolerância $2^{\pm n\epsilon}$. Outro erro é chamar uma sequência de típica apenas porque ela é provável; a tipicidade é uma afirmação sobre a autoinformação normalizada individual, não sobre a ordenação dos resultados por probabilidade.

## Conceitos relacionados

Esta aula se baseia na propriedade de equipartição assintótica e dá suporte ao método dos tipos, à tipicidade conjunta e aos teoremas de codificação de canal.
