# Canais gaussianos MIMO com múltiplas antenas

Um canal gaussiano de múltiplas entradas e múltiplas saídas usa arranjos de antenas no transmissor e no receptor para criar vários modos espaciais paralelos. A decomposição em valores singulares converte o canal matricial em canais próprios independentes cujas capacidades se somam sujeitas a um orçamento de potência compartilhado.

## Modelo de canal MIMO e decomposição SVD

Um canal MIMO sem memória com $N_t$ antenas transmissoras e $N_r$ antenas receptoras tem o modelo linear real ou complexo $\mathbf y=\mathbf H\mathbf x+\mathbf z$, em que $\mathbf H$ é $N_r\times N_t$ e o vetor de ruído tem entradas gaussianas i.i.d. com variância $N$ por entrada. A covariância da entrada $\mathbf Q=\mathbb E[\mathbf x\mathbf x^{\mathsf T}]$ satisfaz $\mathrm{tr}(\mathbf Q)\le P$. Escrevendo a decomposição em valores singulares $\mathbf H=\mathbf U\mathbf\Sigma\mathbf V^{\mathsf T}$ com valores singulares $\sigma_1\ge\dots\ge\sigma_r\ge0$ e $r=\min(N_t,N_r)$, obtêm-se $r$ modos gaussianos paralelos com ganhos de canal $\lambda_i=\sigma_i^2$. A pré-codificação na transmissão ao longo dos vetores singulares à direita e a combinação na recepção ao longo dos vetores singulares à esquerda diagonalizam o canal.

## Capacidade com informação de estado do canal no receptor

Com conhecimento perfeito do canal no receptor, a capacidade em bits por uso real do canal é
$$C=\max_{P_i\ge0,\ \sum P_i\le P}\sum_{i=1}^r \frac12\log_2\left(1+\frac{\lambda_i P_i}{N}\right).$$
O preenchimento por água (water-filling) aplica-se aos modos espaciais com variâncias de ruído efetivas $N/\lambda_i$: $P_i=(\nu-N/\lambda_i)^+$ e $\sum_i P_i=P$. Se todos os valores singulares forem iguais e $P_i=P/r$, a capacidade se reduz a
$$C=\frac r2\log_2\left(1+\frac{\lambda P}{rN}\right).$$
Assim, $r$ modos de ganho igual multiplicam a capacidade por $r$ em SNR baixa, mas o logaritmo também inclui a divisão de potência por $1/r$.

## Formação de feixe, multiplexação e limites de posto

Um canal de posto um tem apenas um valor singular não nulo, de modo que toda a potência vai para um único modo espacial e a capacidade é $\frac12\log_2(1+\lambda P/N)$. Isso é a formação de feixe (beamforming): o ganho de arranjo melhora a SNR de um fluxo, mas não ocorre multiplexação espacial. Quando vários valores singulares são grandes, transmitir vários fluxos proporciona ganho de multiplexação e a capacidade cresce como $r\log_2(\mathrm{SNR})$ em SNR alta. O número máximo de fluxos paralelos é o posto $r\le\min(N_t,N_r)$ e é ainda limitado por quantos valores singulares superam o limiar do preenchimento por água.

## Dedução

A decomposição em valores singulares $\mathbf H=\mathbf U\mathbf\Sigma\mathbf V^{\mathsf T}$ transforma $\mathbf y=\mathbf H\mathbf x+\mathbf z$ em $r=\min(N_t,N_r)$ modos reais independentes com ganhos de canal $\lambda_i=\sigma_i^2$ e variância de ruído $N$. Com potências $P_i\ge0$ e $\sum_i P_i\le P$, a capacidade é
$$C=\max\sum_{i=1}^r\tfrac12\log_2\left(1+\frac{\lambda_i P_i}{N}\right).$$
A condição do multiplicador de Lagrange fornece $1/(N/\lambda_i+P_i)=1/\nu$, logo $P_i=(\nu-N/\lambda_i)^+$. Ganhos iguais com $P_i=P/r$ reduzem isso a $C=\frac r2\log_2(1+\lambda P/(rN))$.

## Exemplo resolvido

Considere um canal MIMO de posto um com ganho de canal $g=4$, potência de transmissão $P=2$ e variância de ruído $N=1$ no modelo real. A capacidade é
$$C=\tfrac12\log_2\left(1+\frac{gP}{N}\right)=\tfrac12\log_2(1+8)=\tfrac12\log_2 9=1,584963\text{ bits por uso}.$$
Agora considere $r=2$ modos próprios iguais, cada um com ganho $\lambda=2$, potência total $P=4$ e ruído $N=1$. A divisão igual de potência dá $P_1=P_2=2$ e capacidade
$$C=2\cdot\tfrac12\log_2\left(1+\frac{2\cdot2}{1}\right)=\log_2 5=2,321928\text{ bits por uso}.$$
Um arranjo de antenas $4\times4$ com ganhos iguais descorrelacionados de posto 4 tem no máximo quatro fluxos espaciais paralelos, pois $\min(4,4)=4$.

## Contraexemplo

O tamanho do arranjo por si só não garante ganho de capacidade proporcional. Se o canal físico tiver posto um porque todos os caminhos de propagação são colineares, o segundo valor singular e os seguintes são nulos. Adicionar uma segunda antena receptora sem um segundo valor singular independente não pode carregar um segundo fluxo, ainda que $N_r=2$. A capacidade permanece $\frac12\log_2(1+\lambda_{\max}P/N)$, que cresce logaritmicamente com a SNR em vez de apresentar o fator de multiplexação dois.

### Erro comum

Um erro comum é multiplicar a capacidade SISO por $\min(N_t,N_r)$ independentemente dos valores singulares ou da divisão de potência. Outro erro é esquecer o fator $1/r$ quando a potência total é dividida igualmente entre $r$ modos, ou aplicar o fator real $1/2$ a um modelo de banda base complexo, em que cada uso complexo já combina duas dimensões reais.

## Conceitos relacionados

Esta aula se baseia em canais gaussianos paralelos e na decomposição em valores singulares e se conecta à formação de feixe e à multiplexação espacial em sistemas sem fio.
