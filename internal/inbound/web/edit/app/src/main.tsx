import { createRoot } from 'react-dom/client'
import { Form } from './Form.tsx'

const data = JSON.parse(document.getElementById('form-data')!.textContent!)
createRoot(document.getElementById('form')!).render(<Form data={data} />)
