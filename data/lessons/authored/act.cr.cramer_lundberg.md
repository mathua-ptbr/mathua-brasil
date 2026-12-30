# Processo de excedente clássico de Cramer-Lundberg

O modelo de Cramer-Lundberg descreve o excedente de uma seguradora como o capital inicial mais a receita de prêmios menos os sinistros agregados, com os sinistros chegando segundo um processo de Poisson e os tamanhos dos sinistros independentes e identicamente distribuídos. É o processo de risco clássico em tempo contínuo usado para estudar solvência, deriva do excedente e a probabilidade de ruína. A condição de lucro líquido exige que os prêmios superem os sinistros esperados, de modo que o excedente tenha deriva positiva.

## Taxa de prêmio com carregamento de segurança

No processo de Cramer-Lundberg, o excedente é $U(t)=u+ct-S(t)$, onde $u\ge0$ é o capital inicial, $c>0$ é a taxa de prêmio por ano e $S(t)=\sum_{i=1}^{N(t)}X_i$ é o total de sinistros até o tempo $t$. As chegadas de sinistros $N(t)$ formam um processo de Poisson com taxa $\lambda>0$, os tamanhos dos sinistros $X_i$ são i.i.d. com média $\mu=\mathrm{E}[X]$, e $N$ é independente da severidade. A saída esperada de sinistros por ano é $\lambda\mu$. Definir $c=(1+\theta)\lambda\mu$ introduz um carregamento de segurança relativo $\theta>0$, de modo que a taxa de prêmio supera os sinistros esperados e a condição de lucro líquido $c>\lambda\mu$ é satisfeita.

## Excedente esperado no tempo t

O excedente esperado no tempo $t$ decorre da linearidade da esperança: $\mathrm{E}[S(t)]=\mathrm{E}[N(t)]\mathrm{E}[X]=\lambda t\mu$, logo $\mathrm{E}[U(t)]=u+ct-\lambda\mu t=u+(c-\lambda\mu)t$. Com a taxa de prêmio $c=(1+\theta)\lambda\mu$, isso é $u+\theta\lambda\mu t$. Com capital inicial $u=10.000$, $\lambda=5$, $\mu=1.000$ e carregamento de segurança $\theta=0,20$, a taxa de prêmio é $c=1,2(5)(1.000)=6.000$ por ano, a deriva é $c-\lambda\mu=1.000$ por ano, e $\mathrm{E}[U(5)]=10.000+5(1.000)=15.000$.

## Excedente antes do primeiro sinistro

O tempo de chegada do primeiro sinistro $T$ é exponencial com taxa $\lambda$ e média $1/\lambda$. Antes de $T$, nenhum sinistro ocorreu, então o excedente imediatamente antes do primeiro sinistro é $U(T^-)=u+cT$. Sua esperança é $u+c/\lambda$, e substituindo $c=(1+\theta)\lambda\mu$ obtém-se $\mathrm{E}[U(T^-)]=u+(1+\theta)\mu$. Com $u=10.000$, $\theta=0,20$ e $\mu=1.000$, isso é $10.000+1,2(1.000)=11.200$, independente da taxa de chegada $\lambda$, porque uma taxa de chegada maior reduz o tempo até o primeiro sinistro em proporção inversa ao prêmio acumulado.

## Definição e notação

O processo de excedente de Cramer-Lundberg é $U(t)=u+ct-\sum_{i=1}^{N(t)}X_i$ para $t\ge0$, onde $u\ge0$ é o capital inicial, $c>0$ é a taxa de prêmio, $N(t)$ é um processo de Poisson de taxa $\lambda>0$, e os tamanhos dos sinistros $X_i$ são i.i.d., independentes de $N$, com média finita $\mu>0$. O carregamento de segurança relativo é $\theta=(c-\lambda\mu)/(\lambda\mu)$ quando $\lambda\mu>0$; a condição de lucro líquido é $c>\lambda\mu$, equivalentemente $\theta>0$. O excedente esperado é $\mathrm{E}[U(t)]=u+(c-\lambda\mu)t$, e o excedente esperado imediatamente antes do primeiro sinistro é $\mathrm{E}[U(T^-)]=u+c/\lambda$.

## Hipóteses e escopo

- As chegadas de sinistros seguem um processo de Poisson homogêneo com intensidade constante $\lambda$, de modo que os tempos entre chegadas são exponenciais independentes com média $1/\lambda$.
- Os tamanhos dos sinistros são independentes e identicamente distribuídos e independentes dos tempos de chegada; a distribuição de severidade tem média finita $\mu$ e, para resultados mais profundos, momentos exponenciais finitos em uma vizinhança de zero.
- Os prêmios são arrecadados continuamente a uma taxa constante $c$ sem despesas, receita de investimentos ou impostos, e os sinistros são pagos imediatamente na chegada.
- A condição de lucro líquido $c>\lambda\mu$ é necessária para que o excedente tenha deriva positiva e para que a probabilidade de ruína frequentemente seja estritamente menor que um.

## Dedução

Como $N(t)$ é Poisson com média $\lambda t$ e independente dos tamanhos dos sinistros, a identidade de Wald e a esperança iterada dão $\mathrm{E}[S(t)]=\mathrm{E}[\mathrm{E}[S(t)\mid N(t)]]=\mathrm{E}[N(t)\mu]=\lambda t\mu$. Subtraindo de $u+ct$ obtém-se $\mathrm{E}[U(t)]=u+(c-\lambda\mu)t$. Escrevendo $c=(1+\theta)\lambda\mu$ obtém-se a deriva $\theta\lambda\mu$. O tempo da primeira chegada $T$ é o mínimo dos tempos de evento de Poisson e tem sobrevivência $\Pr(T>t)=e^{-\lambda t}$, logo densidade $\lambda e^{-\lambda t}$ e média $1/\lambda$. Como nenhum sinistro ocorre antes de $T$, $U(T^-)=u+cT$ e tomando as esperanças obtém-se $u+c/\lambda=u+(1+\theta)\mu$.

## Exemplo resolvido

Tome capital inicial $u=10.000$, taxa de sinistros de Poisson $\lambda=5$ por ano, tamanho médio de sinistro $\mu=1.000$ e carregamento de segurança relativo $\theta=0,20$. A saída anual esperada de sinistros é $\lambda\mu=5.000$, e a taxa de prêmio é $c=(1+0,20)(5.000)=6.000$ por ano. O excedente esperado no tempo $t=5$ é $\mathrm{E}[U(5)]=10.000+(6.000-5.000)(5)=10.000+5.000=15.000$. O excedente esperado imediatamente antes do primeiro sinistro é $\mathrm{E}[U(T^-)]=u+c/\lambda=10.000+6.000/5=11.200$, que é igual a $u+(1+\theta)\mu=10.000+1.200=11.200$.

## Contraexemplo

Se a taxa de prêmio não satisfaz a condição de lucro líquido, por exemplo $c=4.000$ com $\lambda\mu=5.000$, o excedente tem deriva negativa e a ruína final ocorre com probabilidade um para qualquer capital inicial finito no modelo clássico. Outra falha é tratar a trajetória determinística $U(t)=u+ct-\lambda\mu t$ como o excedente real; o processo verdadeiro é aleatório porque $N(t)$ e os tamanhos dos sinistros são aleatórios, e a ruína pode ocorrer mesmo com excedente esperado positivo. Por fim, se as chegadas de sinistros não são de Poisson, mas agrupadas ou dependentes do tempo, a fórmula do excedente esperado ainda decorre apenas das contagens esperadas quando o processo compensado é integrável, mas a probabilidade de ruína e os argumentos de martingal exponencial exigem a estrutura de Poisson de incrementos independentes.

## Erro comum

Um erro comum é omitir o carregamento de segurança e definir $c=\lambda\mu$, o que produz deriva nula e ruína final certa no processo clássico, apesar de o excedente esperado permanecer igual a $u$. Outro erro é escrever a deriva como $c-\mu$ em vez de $c-\lambda\mu$, esquecendo que os sinistros esperados por unidade de tempo incluem a taxa de chegada. No excedente antes do primeiro sinistro, os estudantes frequentemente multiplicam $c$ pelo tempo médio entre chegadas e esquecem de dividir por $\lambda$, obtendo $u+c\lambda$ em vez de $u+c/\lambda$. Por fim, usar $u+(1+\theta)\lambda\mu$ para o excedente antes do sinistro acrescenta um fator extra de $\lambda$ ao termo do sinistro.

## Conceitos relacionados

Esta aula se baseia em Aditividade e afinamento de Poisson composto e Teoria da renovação. Ela fornece a base para Condição de lucro líquido e Coeficiente de ajustamento de Lundberg.
