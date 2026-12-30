# Tábuas de mortalidade e contagens de sobrevivência a partir da raiz

As tábuas de mortalidade resumem a mortalidade como uma sequência de contagens de sobrevivência a partir de uma raiz conveniente, como $l_0=100{,}000$. As colunas tabuladas $l_x$, $d_x$, $p_x$ e $q_x$ estão ligadas por identidades exatas e fornecem os dados discretos a partir dos quais os prêmios e as reservas são calculados. Compreender a escala da raiz e as relações entre as colunas evita erros comuns na leitura ou na construção das entradas da tábua.

## Raiz, mortes e probabilidade de mortalidade em um ano

Uma tábua de mortalidade parte de uma raiz $l_0$ e registra $l_x$, o número de sobreviventes até a idade exata $x$, juntamente com o decréscimo anual $d_x=l_x-l_{x+1}$. As identidades exatas são $p_x=l_{x+1}/l_x$, $q_x=d_x/l_x=1-p_x$ e $d_x=l_x q_x$. Como todas as contagens são proporcionais à raiz, escolher uma raiz diferente reescala cada $l_x$ e $d_x$ pelo mesmo fator sem alterar $p_x$, $q_x$ ou qualquer razão de sobrevivência. Por exemplo, com raiz $100{,}000$ e $d_{40}=1200$, a probabilidade de morte em um ano é $q_{40}=1200/100000=0.012$ e $l_{41}=98{,}800$.

## Mortes diferidas e sobrevivência temporária

As quantidades plurianuais são razões de contagens de sobrevivência: ${}_t p_x=l_{x+t}/l_x$, ${}_t q_x=(l_x-l_{x+t})/l_x$, e a probabilidade diferida de morrer entre as idades $x+t$ e $x+t+u$ é ${}_{t|u}q_x=(l_{x+t}-l_{x+t+u})/l_x$. As mortes esperadas entre essas idades, dentre $l_x$ vidas, são diretamente iguais a $l_{x+t}-l_{x+t+u}$, o que é uma das razões pelas quais os atuários trabalham com contagens. Por exemplo, se $l_{40}=100{,}000$, $l_{45}=94{,}000$ e $l_{48}=91{,}000$, então ${}_5 q_{40}=0.06$ e ${}_{5|3}q_{40}=(94000-91000)/100000=0.03$.

## Taxa central de mortalidade a partir da exposição da tábua de mortalidade

A taxa central de mortalidade $m_x$ divide as mortes ocorridas durante o ano pela exposição média ao risco, em vez de dividi-las pela contagem inicial. Sob a hipótese de distribuição uniforme das mortes, o número médio de vivos durante o ano é $L_x=l_x-d_x/2$, de modo que $m_x=d_x/(l_x-d_x/2)=q_x/(1-q_x/2)$. A relação de probabilidade correspondente é $q_x=2m_x/(2+m_x)$. As taxas centrais são convenientes quando a mortalidade é estimada a partir de dados de exposição populacional, porque alinham as mortes com os anos-pessoa, enquanto $q_x$ é a probabilidade necessária para uma vida com idade exata $x$.

## Definição e notação

Uma tábua de mortalidade de idade $x$ registra uma raiz $l_0>0$ e uma sequência não crescente de contagens de sobrevivência $l_x\ge0$ com $l_{x+1}\le l_x$. A contagem de mortes em um ano é $d_x=l_x-l_{x+1}$, a probabilidade anual de morte é $q_x=d_x/l_x$ para $l_x>0$, a probabilidade de sobrevivência é $p_x=1-q_x=l_{x+1}/l_x$, e a taxa central de mortalidade sob mortes uniformes é $m_x=d_x/(l_x-d_x/2)$. Todas as probabilidades são invariantes sob reescalonamento da raiz, enquanto as contagens escalam linearmente.

## Hipóteses e escopo

- A tábua é construída em idades inteiras e supõe que não há migração nem novos entrantes após o estabelecimento da coorte da raiz.
- As relações $q_x=d_x/l_x$ e ${}_t p_x=l_{x+t}/l_x$ exigem $l_x>0$; as entradas na idade limite ou além dela, onde $l_x=0$, ficam indefinidas.
- A relação da taxa central $m_x=q_x/(1-q_x/2)$ usa a distribuição uniforme das mortes dentro de cada ano, a menos que uma coluna de exposição $L_x$ seja fornecida diretamente.
- A escolha da raiz é arbitrária para as probabilidades, mas fixa a escala das contagens e das mortes esperadas.

## Dedução

Como $d_x$ mortes ocorrem entre $l_x$ vidas vivas na idade exata $x$ e nenhuma outra saída é modelada, $q_x=d_x/l_x$ e $p_x=1-q_x=(l_x-d_x)/l_x=l_{x+1}/l_x$. O produto telescópico dá ${}_t p_x=\prod_{j=0}^{t-1}p_{x+j}=l_{x+t}/l_x$. Somando as mortes da idade $x+t$ até $x+t+u$, obtém-se $l_{x+t}-l_{x+t+u}$ sobreviventes perdidos, e dividindo por $l_x$ obtém-se ${}_{t|u}q_x$. Sob mortes uniformes, a exposição é $\int_0^1(l_x-s d_x)\,ds=l_x-d_x/2$, de modo que $m_x=d_x/(l_x-d_x/2)$. Substituindo $d_x=l_x q_x$, obtém-se $m_x=q_x/(1-q_x/2)$ e, resolvendo para $q_x$, obtém-se $q_x=2m_x/(2+m_x)$.

## Exemplo resolvido

Considere uma tábua de mortalidade com $l_{40}=100{,}000$ e $d_{40}=1{,}200$. Então $q_{40}=1{,}200/100{,}000=0.012$, $p_{40}=0.988$ e $l_{41}=98{,}800$. Se outras entradas fornecerem $l_{45}=94{,}000$ e $l_{48}=91{,}000$, então a sobrevivência de cinco anos a partir da idade 40 é $l_{45}/l_{40}=0.94$, a probabilidade de morte em cinco anos é 0.06, e ${}_{5|3}q_{40}=(94{,}000-91{,}000)/100{,}000=0.03$. Sob mortes uniformes, a taxa central na idade 40 é $m_{40}=1{,}200/(100{,}000-600)=1{,}200/99{,}400=0.012072$. Usando o atalho $m_{40}=q_{40}/(1-q_{40}/2)=0.012/0.994=0.012072$, obtém-se o mesmo resultado.

## Contraexemplo

Suponha que alguém calcule $q_{40}$ dividindo $d_{40}$ por $l_{41}=98{,}800$ em vez de $l_{40}=100{,}000$. O resultado $1{,}200/98{,}800=0.012146$ não é igual à probabilidade de que uma vida com idade 40 morra antes dos 41 anos, porque o denominador deve ser o número de vivos no início do ano. Outro atalho inválido é aplicar a fórmula da taxa central sob UDD a uma tábua em que as mortes se concentram no primeiro mês do ano; a exposição fica então mais próxima de $l_x$ do que de $l_x-d_x/2$, de modo que a aproximação UDD superestima sistematicamente a exposição média e subestima $m_x$.

## Erro comum

Um erro comum é tratar a raiz como denominador de probabilidade em todas as razões, ou supor que mudar a raiz de $100{,}000$ para $10{,}000$ altera $q_x$. Tanto $l_x$ quanto $d_x$ escalam pelo mesmo fator, de modo que as razões permanecem inalteradas. Outro erro frequente é confundir $q_x$ com $m_x$: $q_x$ é uma probabilidade limitada superiormente por um, enquanto $m_x$ é uma taxa que pode exceder um quando a mortalidade é muito alta; as duas coincidem apenas no limite de mortalidade pequena.

## Conceitos relacionados

Esta aula se baseia em Tempo de vida futuro discreto e esperança de vida. Ela fornece a base para a hipótese de distribuição uniforme das mortes em idades fracionárias, tábuas de mortalidade seletas e últimas e estimação da taxa central de mortalidade e da exposição.
