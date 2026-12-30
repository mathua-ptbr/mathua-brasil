# Dinâmica de doenças transmitidas por vetores de Ross-Macdonald

A malária e outras infecções transmitidas por vetores circulam entre hospedeiros humanos e mosquitos vetores. O modelo de Ross-Macdonald acompanha as frações de hospedeiros e vetores infectados e inclui densidade de vetores, taxa de picada, probabilidades de transmissão, mortalidade dos vetores e um período de incubação extrínseco. O número de reprodução resultante é uma raiz quadrada de um produto porque a transmissão precisa completar um ciclo completo hospedeiro-vetor-hospedeiro.

## Hipóteses do modelo

Seja $h(t)\in[0,1]$ a fração de hospedeiros infectados e $z(t)\in[0,1]$ a fração de vetores infecciosos. Seja $m$ o número de vetores por hospedeiro, $a$ o número de picadas por vetor por dia, $b$ a probabilidade de uma picada transmitir a infecção do vetor para o hospedeiro e $c$ a probabilidade de uma picada transmitir do hospedeiro para o vetor. A mortalidade dos vetores é $\mu>0$ por dia, a taxa de recuperação dos hospedeiros é $r>0$ por dia e o período de incubação extrínseco é $\tau\ge 0$ dias, durante os quais os vetores infectados podem morrer à taxa $\mu$. O modelo usa picada dependente da frequência e mistura homogênea, sem mortalidade dos hospedeiros por infecção e sem imigração de vetores além de $m$ constante.

## Dedução

### Equações de transmissão de Ross-Macdonald

As infecções incidentes em hospedeiros ocorrem à taxa $mab\,z(1-h)$ porque $m$ vetores por hospedeiro picam à taxa $a$, transmitem com probabilidade $b$ e $z$ é a fração de vetores infecciosos. Os hospedeiros se recuperam à taxa $r$. Os vetores se infectam à taxa $ac\,h(1-z)$ e os vetores infecciosos são eliminados pela mortalidade $\mu$. Com o fator de sobrevivência à incubação extrínseca $e^{-\mu\tau}$, o termo de produção de vetores infecciosos é ponderado pela sobrevivência ao longo da latência. Próximo do estado livre de doença $h,z\approx 0$, as equações linearizadas são $dh/dt=mab\,e^{-\mu\tau}z-rh$ e $dz/dt=ac\,h-\mu z$. O fator de sobrevivência ao atraso multiplica o termo de transmissão vetor-para-hospedeiro porque um vetor infectado hoje só se torna infeccioso após $\tau$ dias se sobreviver.

## Capacidade vetorial e R0

O sistema linearizado tem jacobiano $\begin{pmatrix}-r&mab e^{-\mu\tau}\\ ac&-\mu\end{pmatrix}$. Sua matriz de próxima geração é obtida movendo as taxas de remoção para o denominador, resultando em $K=\begin{pmatrix}0&mab e^{-\mu\tau}/\mu\\ ac/r&0\end{pmatrix}$. Seu raio espectral é $R_0=\sqrt{\frac{m a^2 b c e^{-\mu\tau}}{r\mu}}$. A quantidade $C=\frac{m a^2 b c e^{-\mu\tau}}{\mu}$ é a capacidade vetorial, o número esperado de picadas infecciosas em hospedeiros por hospedeiro infeccioso por dia se todos os hospedeiros fossem infecciosos. Ela exclui a recuperação dos hospedeiros $1/r$; incluindo a recuperação dos hospedeiros via $r$, obtém-se $R_0^2=C/r$. Como a transmissão alterna entre hospedeiro e vetor, $R_0$ contém a raiz quadrada do produto das duas etapas de transmissão.

## Densidade crítica de vetores e controle

Igualando $R_0=1$, obtém-se a razão crítica vetor-por-hospedeiro $m_c=\frac{r\mu}{a^2 b c e^{-\mu\tau}}$. Uma intervenção de controle de vetores pode reduzir $m$, diminuir a taxa de picada $a$, encurtar a vida dos vetores aumentando $\mu$ ou reduzir as probabilidades de transmissão $b$ e $c$. Como $R_0$ depende de $a^2$ e de $e^{-\mu\tau}/\mu$, aumentar a mortalidade dos vetores ataca tanto a densidade de vetores quanto a sobrevivência durante a incubação. Se $m<m_c$, então $R_0<1$ e a transmissão sustentada não é possível no estado livre de doença. Se $m>m_c$, a transmissão endêmica pode persistir. A fórmula mostra por que o controle voltado a mosquitos adultos pode ser muito mais poderoso do que reduzir apenas a densidade de vetores com mortalidade fixa.

## Exemplo resolvido

Tome $m=10$, $a=0.5$ picadas por vetor por dia, $b=0.3$, $c=0.4$, $\mu=0.1$ por dia, $r=0.2$ por dia e $\tau=10$ dias. Então $e^{-\mu\tau}=e^{-1}\approx 0.3679$. O numerador de $R_0^2$ é $m a^2 b c e^{-\mu\tau}=10\cdot 0.25\cdot 0.3\cdot 0.4\cdot 0.3679\approx 0.1104$ e o denominador é $r\mu=0.2\cdot 0.1=0.02$. Assim, $R_0^2\approx 5.52$ e $R_0\approx 2.35>1$. A capacidade vetorial é $C=m a^2 b c e^{-\mu\tau}/\mu\approx 0.1104/0.1=1.104$ picadas infecciosas por hospedeiro por dia. A razão crítica de vetores é $m_c=(r\mu)/(a^2 b c e^{-\mu\tau})=0.02/(0.25\cdot 0.3\cdot 0.4\cdot 0.3679)\approx 1.81$ vetores por hospedeiro.

## Contraexemplo e limitações

O modelo simples de Ross-Macdonald assume densidade constante de vetores, picada homogênea e ausência de superinfecção ou imunidade nos hospedeiros. Na realidade, a picada do mosquito é heterogênea, os vetores podem se alimentar de múltiplos hospedeiros e a infecciosidade dos hospedeiros varia ao longo do tempo. A fórmula depende de a taxa de picada ser definida por vetor ou por hospedeiro; dobrar $a$ no lugar errado altera $R_0$ por um fator de 2 em vez de 4. Além disso, a incubação extrínseca só é incorporada de forma aproximada via $e^{-\mu\tau}$; se a mortalidade durante a incubação depender da idade, o fator de sobrevivência será diferente. Por fim, quando $\mu=0$, a expressão diverge porque os vetores nunca morrem e a linearização do estado estacionário falha.

### Erro comum

Os estudantes frequentemente escrevem $R_0=m a^2 b c e^{-\mu\tau}/(r\mu)$ sem a raiz quadrada. Essa quantidade é $R_0^2$, o produto das duas etapas, e usá-la como $R_0$ classifica incorretamente o comportamento de limiar próximo de um. Outro erro é omitir o fator $a^2$ e contar a picada apenas uma vez; a transmissão exige uma picada para infectar o vetor e outra para infectar o hospedeiro. Por fim, podem tratar $e^{-\mu\tau}$ como crescente com $\mu$; a sobrevivência durante a incubação diminui à medida que a mortalidade aumenta.

## Conceitos relacionados

Esta aula se baseia na matriz de próxima geração e em R0. Ela se conecta ao controle de vetores, à modelagem da malária e a ciclos de transmissão com múltiplos hospedeiros.
