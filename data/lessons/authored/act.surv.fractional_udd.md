# Suposição de distribuição uniforme de mortes em idades fracionárias

As tábuas de mortalidade normalmente listam a mortalidade em idades inteiras, enquanto sinistros e pagamentos de anuidades ocorrem em datas com frações de ano. A suposição de distribuição uniforme de mortes interpola entre idades inteiras tornando o número de sobreviventes uma função linear da idade dentro de cada ano de vida. Ela fornece fórmulas simples para sobrevivência fracionária e risco fracionário, e é a ponte padrão entre tábuas anuais e cálculos em idades fracionárias.

## Sobrevivência a uma idade fracionária sob UDD

Sob a suposição de distribuição uniforme de mortes, as mortes são distribuídas uniformemente ao longo de cada ano de idade, de modo que, para $x$ inteiro e $0\le s\le1$, o número de sobreviventes satisfaz $l_{x+s}=l_x-s d_x=l_x(1-s q_x)$. Dividindo por $l_x$, obtém-se ${}_s p_x=1-s q_x$ e ${}_s q_x=s q_x$. A interpolação é linear em $s$ e une os valores nas idades inteiras em $s=0$ e $s=1$. Por exemplo, se $q_{60}=0.02$, então a sobrevivência de meio ano é ${}_{0.5}p_{60}=1-0.5(0.02)=0.99$ e a probabilidade de morte em meio ano é 0,01.

## Mortes fracionárias dentro de um ano de apólice

Para um subintervalo dentro de um ano, a probabilidade de morrer entre as idades $x+s$ e $x+t$ com $0\le s<t\le1$, medida incondicionalmente a partir da idade $x$, é ${}_{s|t-s}q_x={}_s p_x-{}_t p_x=(t-s)q_x$. Se a questão condiciona ao fato de estar vivo na idade $x+s$, a probabilidade restante de morrer antes de $x+t$ é $\frac{(t-s)q_x}{1-s q_x}$. Sob UDD, a probabilidade diferida incondicional é simplesmente o comprimento $t-s$ multiplicado pela taxa anual $q_x$. Para $s=0.25$, $t=0.75$ e $q_x=0.08$, isso dá $0.5(0.08)=0.04$.

## Força de mortalidade sob UDD

Derivando a sobrevivência linear, obtém-se a força de mortalidade dentro do ano. Como ${}_s p_x=1-s q_x$, a densidade condicional de morte na idade $x+s$ dado sobrevivência até $x+s$ é $\mu_{x+s}=q_x/(1-s q_x)$ para $0\le s<1$. A força é crescente em $s$ porque as mortes são uniformes em número enquanto a população exposta diminui linearmente. Essa fórmula é útil para seguros contínuos e para conciliar taxas de tábuas anuais com modelos em tempo contínuo. Em $s=0$, a força é igual a $q_x$, e quando $s\to1$ ela tende a $q_x/(1-q_x)$, que é a probabilidade condicional $q_{x+1}$ se o próximo ano repetisse o mesmo padrão.

## Definição e notação

A suposição de distribuição uniforme de mortes define $l_{x+s}=l_x-s d_x$ para toda idade inteira $x$ e $0\le s\le1$. Equivalentemente, ${}_s p_x=1-s q_x$, ${}_s q_x=s q_x$, e para $0\le s<t\le1$ a probabilidade de morte entre as idades fracionárias $x+s$ e $x+t$ é $(t-s)q_x$ quando medida a partir da idade $x$. A força fracionária segue por derivação como $\mu_{x+s}=q_x/(1-s q_x)$. A UDD exige $0\le q_x\le1$ e é aplicada separadamente dentro de cada ano de idade.

## Hipóteses e escopo

- As mortes são uniformemente distribuídas em número, não apenas em probabilidade, ao longo de cada ano de idade.
- A probabilidade anual de morte satisfaz $0\le q_x\le1$; a interpolação linear é aplicada apenas para $0\le s\le1$.
- A suposição reinicia em cada idade inteira, portanto não exige a mesma forma entre anos diferentes.
- A força derivada $\mu_{x+s}=q_x/(1-s q_x)$ é válida apenas dentro do ano; uma curva de sobrevivência linear por partes geralmente apresenta saltos de inclinação nas idades inteiras.

## Dedução

Mortes uniformes significam que $d_x$ mortes ocorrem com densidade constante ao longo do ano, de modo que o número de vivos em $x+s$ é $l_x-s d_x$. Dividindo por $l_x$, obtém-se ${}_s p_x=1-s q_x$ e, subtraindo de um, obtém-se ${}_s q_x=s q_x$. Tomando a diferença em $t$ e $s$, obtém-se ${}_{s|t-s}q_x={}_s p_x-{}_t p_x=(t-s)q_x$. Para a força, derive ${}_s p_x$ em relação a $s$: $\frac{d}{ds}{}_s p_x=-q_x$, e como a densidade satisfaz $f_{T_x}(s)=-S'(s)={}_s p_x\,\mu_{x+s}$, dividindo por ${}_s p_x$ obtém-se $\mu_{x+s}=q_x/(1-s q_x)$.

## Exemplo resolvido

Tome $q_{60}=0.02$. A probabilidade de sobreviver até a idade 60,5 é ${}_{0.5}p_{60}=1-0.5(0.02)=0.99$. A probabilidade de morrer entre as idades 60,25 e 60,75 é $(0.75-0.25)(0.02)=0.01$. Dado que se sobreviveu até a idade 60,5, a probabilidade de morrer antes de 60,75 é a razão condicional $0.01/0.99=0.010101$. A força de mortalidade na idade 60,5 é $\mu_{60.5}=0.02/(1-0.5(0.02))=0.02/0.99=0.020202$ por ano. Como verificação de consistência, observe que $1-{}_{0.5}p_{60}=0.01$ e a probabilidade incondicional de morrer no segundo semestre do ano também é igual a 0,01, refletindo mortes uniformes em número.

## Contraexemplo

A UDD não é apropriada quando a mortalidade está fortemente concentrada no início de um ano de apólice, como na mortalidade seletiva ou no risco pós-operatório imediato. Suponha $q_x=0.20$, mas todas as mortes ocorrem no primeiro trimestre, de modo que ${}_{0.5}p_x=0.90$. A UDD preveria ${}_{0.5}p_x=1-0.5(0.20)=0.90$, o que por acaso concorda aqui para a sobrevivência de meio ano, mas preveria ${}_{0.25}p_x=0.95$, enquanto, se as mortes estão concentradas no início, a verdadeira sobrevivência de um quarto de ano poderia ser 0,91. Mais diretamente, derivando a UDD, prevê-se uma força contínua $\mu_{x+s}=0.20/(1-0.20s)$ que é suave e crescente, enquanto um padrão com mortes concentradas no início tem um risco muito maior no começo do ano. Assim, a UDD falha para riscos fracionários e intervalos fracionários quando a suposição de número uniforme é falsa.

## Erro comum

Um erro comum é escrever ${}_s p_x=(1-q_x)^s$ sob UDD; essa expressão é a interpolação de força constante, não a interpolação linear. Para $q_x=0.20$ e $s=0.5$, a UDD dá $1-0.10=0.90$, enquanto a força constante dá $\sqrt{0.80}=0.894427$. Outro erro é esquecer o condicionamento quando um intervalo fracionário começa após a idade $x+s$: a probabilidade de morrer em $[x+s,x+t]$ dado sobrevivência até $x+s$ é $(t-s)q_x/(1-s q_x)$, e não simplesmente $(t-s)q_x$.

## Conceitos relacionados

Esta aula se baseia em Tábuas de mortalidade e contagens de sobrevivência a partir da raiz. Ela fornece a base para as suposições de força constante e de Balducci em idades fracionárias e para anuidades pagáveis mensalmente e m-ésimos e Woolhouse.
