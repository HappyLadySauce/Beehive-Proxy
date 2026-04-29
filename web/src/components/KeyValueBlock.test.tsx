import { render, screen } from '@testing-library/react'
import { KeyValueBlock } from './KeyValueBlock'

describe('KeyValueBlock', () => {
  it('renders empty state when no entries exist', () => {
    render(<KeyValueBlock title="Headers" data={{}} />)
    expect(screen.getByText('No data')).toBeInTheDocument()
  })

  it('renders key-value pairs', () => {
    render(<KeyValueBlock title="Headers" data={{ foo: 'bar' }} />)
    expect(screen.getByText('foo:')).toBeInTheDocument()
    expect(screen.getByText('bar')).toBeInTheDocument()
  })
})
